package monitor

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"LManger/internal/sshpool"
)

// GPUProcess represents a compute process running on a GPU, mapped to a Docker container if applicable.
type GPUProcess struct {
	GPUIndex      int    `json:"gpuIndex"`
	GPUUUID       string `json:"gpuUuid"`
	PID           int    `json:"pid"`
	ProcessName   string `json:"processName"`
	UsedMemMB     int    `json:"usedMemMb"`
	ContainerID   string `json:"containerId"`
	ContainerName string `json:"containerName"`
}

// GPUCard represents an NVIDIA GPU card and its active processes.
type GPUCard struct {
	Index      int          `json:"index"`
	UUID       string       `json:"uuid"`
	Name       string       `json:"name"`
	Util       float64      `json:"util"`
	MemUsedMB  int          `json:"memUsedMb"`
	MemTotalMB int          `json:"memTotalMb"`
	TempC      int          `json:"tempC"`
	Processes  []GPUProcess `json:"processes"`
}

// TopProcess represents a high-usage host process with optional Docker container attribution.
type TopProcess struct {
	PID           int     `json:"pid"`
	CPU           float64 `json:"cpu"`
	Mem           float64 `json:"mem"`
	RSSMB         float64 `json:"rssMb"`
	Command       string  `json:"command"`
	ContainerID   string  `json:"containerId"`
	ContainerName string  `json:"containerName"`
}

// ContainerGPUUsage summarizes a container's GPU memory footprint for quick badges.
type ContainerGPUUsage struct {
	GPUIndex   int    `json:"gpuIndex"`
	GPUName    string `json:"gpuName"`
	UsedMemMB  int    `json:"usedMemMb"`
	MemTotalMB int    `json:"memTotalMb"`
	PID        int    `json:"pid"`
}

// HostRadar aggregates Top processes, GPU cards, and PID->Container mappings for a server.
type HostRadar struct {
	ServerID      int64                          `json:"serverId"`
	HasGPU        bool                           `json:"hasGpu"`
	GPUs          []GPUCard                      `json:"gpus"`
	TopProcs      []TopProcess                   `json:"topProcs"`
	ContainerGPUs map[string][]ContainerGPUUsage `json:"containerGpus"`
	UpdatedAt     string                         `json:"updatedAt"`
}

// Service collects host-level process and GPU telemetry correlated to Docker containers.
type Service struct {
	pool *sshpool.Pool
}

// NewService creates a new host radar monitor service.
func NewService(pool *sshpool.Pool) *Service {
	return &Service{pool: pool}
}

var containerIDHexRe = regexp.MustCompile(`[a-f0-9]{64}`)

// GetHostRadar executes a single lightweight SSH script to gather Docker IDs, Top processes,
// nvidia-smi cards & processes, and /proc/<pid>/cgroup attributions.
func (s *Service) GetHostRadar(ctx context.Context, serverID int64) (*HostRadar, error) {
	script := `sh -c '
PATH="$PATH:/usr/local/bin:/usr/bin:/sbin"
echo "===CONTAINERS==="
docker ps --no-trunc --format "{{.ID}}|{{.Names}}" 2>/dev/null || true

echo "===TOP==="
ps -eo pid=,pcpu=,pmem=,rss=,comm= --sort=-pcpu 2>/dev/null | head -n 20 | while read -r pid cpu mem rss comm; do
  [ -z "$pid" ] && continue
  cg=$(cat "/proc/$pid/cgroup" 2>/dev/null | tr "\n" " ")
  echo "$pid|$cpu|$mem|$rss|$comm|$cg"
done

echo "===GPU_CARDS==="
if command -v nvidia-smi >/dev/null 2>&1; then
  nvidia-smi --query-gpu=index,uuid,name,utilization.gpu,memory.used,memory.total,temperature.gpu --format=csv,noheader,nounits 2>/dev/null || true
  echo "===GPU_PROCS==="
  nvidia-smi --query-compute-apps=gpu_uuid,pid,process_name,used_memory --format=csv,noheader,nounits 2>/dev/null | while IFS="," read -r guuid gpid pname gmem; do
    gpid_trim=$(echo "$gpid" | tr -d " ")
    [ -z "$gpid_trim" ] && continue
    cg=$(cat "/proc/$gpid_trim/cgroup" 2>/dev/null | tr "\n" " ")
    echo "$guuid|$gpid_trim|$pname|$gmem|$cg"
  done
else
  echo "===GPU_PROCS==="
fi
'`

	out, stderr, err := s.pool.RunCommand(ctx, serverID, script)
	if err != nil {
		msg := strings.TrimSpace(stderr)
		if msg == "" {
			msg = err.Error()
		}
		return nil, fmt.Errorf("host radar failed: %s", msg)
	}
	return parseHostRadarOutput(serverID, out), nil
}

func parseHostRadarOutput(serverID int64, raw string) *HostRadar {
	radar := &HostRadar{
		ServerID:      serverID,
		GPUs:          make([]GPUCard, 0),
		TopProcs:      make([]TopProcess, 0),
		ContainerGPUs: make(map[string][]ContainerGPUUsage),
		UpdatedAt:     time.Now().Format("15:04:05"),
	}

	section := ""
	cidToName := make(map[string]string)
	uuidToGPUIdx := make(map[string]int)

	lines := strings.Split(raw, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		switch line {
		case "===CONTAINERS===", "===TOP===", "===GPU_CARDS===", "===GPU_PROCS===":
			section = line
			continue
		}

		switch section {
		case "===CONTAINERS===":
			parts := strings.SplitN(line, "|", 2)
			if len(parts) == 2 {
				cid := strings.TrimSpace(parts[0])
				name := strings.TrimPrefix(strings.TrimSpace(parts[1]), "/")
				if cid != "" && name != "" {
					cidToName[cid] = name
					if len(cid) >= 12 {
						cidToName[cid[:12]] = name
					}
				}
			}

		case "===TOP===":
			parts := strings.SplitN(line, "|", 6)
			if len(parts) < 5 {
				continue
			}
			pid, _ := strconv.Atoi(strings.TrimSpace(parts[0]))
			cpu, _ := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
			mem, _ := strconv.ParseFloat(strings.TrimSpace(parts[2]), 64)
			rssKB, _ := strconv.ParseFloat(strings.TrimSpace(parts[3]), 64)
			comm := strings.TrimSpace(parts[4])
			cg := ""
			if len(parts) >= 6 {
				cg = parts[5]
			}
			cid, cname := resolveContainerFromCgroup(cg, cidToName)
			radar.TopProcs = append(radar.TopProcs, TopProcess{
				PID:           pid,
				CPU:           cpu,
				Mem:           mem,
				RSSMB:         rssKB / 1024.0,
				Command:       comm,
				ContainerID:   cid,
				ContainerName: cname,
			})

		case "===GPU_CARDS===":
			parts := strings.Split(line, ",")
			if len(parts) < 7 {
				continue
			}
			idx, _ := strconv.Atoi(strings.TrimSpace(parts[0]))
			uuid := strings.TrimSpace(parts[1])
			name := strings.TrimSpace(parts[2])
			util, _ := strconv.ParseFloat(strings.TrimSpace(parts[3]), 64)
			memUsed, _ := strconv.Atoi(strings.TrimSpace(parts[4]))
			memTotal, _ := strconv.Atoi(strings.TrimSpace(parts[5]))
			tempC, _ := strconv.Atoi(strings.TrimSpace(parts[6]))

			radar.HasGPU = true
			uuidToGPUIdx[uuid] = len(radar.GPUs)
			radar.GPUs = append(radar.GPUs, GPUCard{
				Index:      idx,
				UUID:       uuid,
				Name:       name,
				Util:       util,
				MemUsedMB:  memUsed,
				MemTotalMB: memTotal,
				TempC:      tempC,
				Processes:  make([]GPUProcess, 0),
			})

		case "===GPU_PROCS===":
			parts := strings.SplitN(line, "|", 5)
			if len(parts) < 4 {
				continue
			}
			guuid := strings.TrimSpace(parts[0])
			pid, _ := strconv.Atoi(strings.TrimSpace(parts[1]))
			pname := strings.TrimSpace(parts[2])
			memMB, _ := strconv.Atoi(strings.TrimSpace(parts[3]))
			cg := ""
			if len(parts) >= 5 {
				cg = parts[4]
			}
			cid, cname := resolveContainerFromCgroup(cg, cidToName)

			gpuIdx := -1
			gpuName := ""
			gpuTotal := 0
			if pos, ok := uuidToGPUIdx[guuid]; ok {
				gpuIdx = radar.GPUs[pos].Index
				gpuName = radar.GPUs[pos].Name
				gpuTotal = radar.GPUs[pos].MemTotalMB
				radar.GPUs[pos].Processes = append(radar.GPUs[pos].Processes, GPUProcess{
					GPUIndex:      gpuIdx,
					GPUUUID:       guuid,
					PID:           pid,
					ProcessName:   pname,
					UsedMemMB:     memMB,
					ContainerID:   cid,
					ContainerName: cname,
				})
			}

			if cname != "" {
				radar.ContainerGPUs[cname] = append(radar.ContainerGPUs[cname], ContainerGPUUsage{
					GPUIndex:   gpuIdx,
					GPUName:    gpuName,
					UsedMemMB:  memMB,
					MemTotalMB: gpuTotal,
					PID:        pid,
				})
			}
		}
	}

	return radar
}

func resolveContainerFromCgroup(cgroup string, cidToName map[string]string) (string, string) {
	if cgroup == "" {
		return "", ""
	}
	matches := containerIDHexRe.FindAllString(cgroup, -1)
	for _, m := range matches {
		if name, ok := cidToName[m]; ok {
			return m[:12], name
		}
		if len(m) >= 12 {
			if name, ok := cidToName[m[:12]]; ok {
				return m[:12], name
			}
		}
	}
	return "", ""
}
