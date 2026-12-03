package monitor

import "testing"

func TestParseHostRadarOutput(t *testing.T) {
	cid := "a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2"
	sample := `===CONTAINERS===
` + cid + `|vllm-qwen25
===TOP===
18422|98.5|14.2|4194304|python3|0::/system.slice/docker-` + cid + `.scope
1001|1.2|0.5|20480|sshd|0::/system.slice/ssh.service
===GPU_CARDS===
0, GPU-1234, NVIDIA GeForce RTX 4090, 92, 21500, 24564, 68
===GPU_PROCS===
GPU-1234|18422|python3|21400|0::/system.slice/docker-` + cid + `.scope
`
	r := parseHostRadarOutput(1, sample)
	if !r.HasGPU || len(r.GPUs) != 1 {
		t.Fatalf("expected 1 GPU, got hasGpu=%v len=%d", r.HasGPU, len(r.GPUs))
	}
	if len(r.GPUs[0].Processes) != 1 || r.GPUs[0].Processes[0].ContainerName != "vllm-qwen25" {
		t.Fatalf("expected GPU process mapped to vllm-qwen25, got %+v", r.GPUs[0].Processes)
	}
	if len(r.TopProcs) != 2 || r.TopProcs[0].ContainerName != "vllm-qwen25" || r.TopProcs[1].ContainerName != "" {
		t.Fatalf("unexpected TopProcs: %+v", r.TopProcs)
	}
	if len(r.ContainerGPUs["vllm-qwen25"]) != 1 || r.ContainerGPUs["vllm-qwen25"][0].UsedMemMB != 21400 {
		t.Fatalf("unexpected ContainerGPUs: %+v", r.ContainerGPUs)
	}
}
