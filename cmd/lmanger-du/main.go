//go:build linux

package main

import (
	"container/heap"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"
)

type FileEntry struct {
	Path    string `json:"path"`
	Size    int64  `json:"size"`
	ModTime string `json:"modTime"`
}

type DirNode struct {
	Name       string     `json:"name"`
	Path       string     `json:"path"`
	Bytes      int64      `json:"bytes"`
	FileCount  int64      `json:"fileCount"`
	IsDir      bool       `json:"isDir"`
	Children   []*DirNode `json:"children,omitempty"`
}

type ScanReport struct {
	RootPath     string      `json:"rootPath"`
	TotalBytes   int64       `json:"totalBytes"`
	TotalFiles   int64       `json:"totalFiles"`
	TotalDirs    int64       `json:"totalDirs"`
	SkippedCount int64       `json:"skippedCount"`
	DurationMs   int64       `json:"durationMs"`
	Children     []*DirNode  `json:"children"`
	TopFiles     []FileEntry `json:"topFiles"`
}

// Min-heap for streaming Top-N largest files with O(N) memory (only keeps N items).
type fileMinHeap []FileEntry

func (h fileMinHeap) Len() int           { return len(h) }
func (h fileMinHeap) Less(i, j int) bool { return h[i].Size < h[j].Size }
func (h fileMinHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *fileMinHeap) Push(x any)        { *h = append(*h, x.(FileEntry)) }
func (h *fileMinHeap) Pop() any {
	old := *h
	n := len(old)
	item := old[n-1]
	*h = old[:n-1]
	return item
}

type inodeKey struct {
	dev uint64
	ino uint64
}

type scanner struct {
	rootDev   uint64
	oneFS     bool
	topN      int
	maxDepth  int
	sem       chan struct{}
	skipPaths map[string]struct{}

	mu           sync.Mutex
	seenInodes   map[inodeKey]struct{}
	topHeap      fileMinHeap
	totalFiles   int64
	totalDirs    int64
	skippedCount int64
}

func (s *scanner) recordFile(path string, size int64, modTime time.Time) {
	s.mu.Lock()
	s.totalFiles++
	if s.topN > 0 && size > 0 {
		if len(s.topHeap) < s.topN {
			heap.Push(&s.topHeap, FileEntry{
				Path:    path,
				Size:    size,
				ModTime: modTime.Format("2006-01-02 15:04"),
			})
		} else if size > s.topHeap[0].Size {
			s.topHeap[0] = FileEntry{
				Path:    path,
				Size:    size,
				ModTime: modTime.Format("2006-01-02 15:04"),
			}
			heap.Fix(&s.topHeap, 0)
		}
	}
	s.mu.Unlock()
}

func (s *scanner) incSkipped() {
	s.mu.Lock()
	s.skippedCount++
	s.mu.Unlock()
}

func (s *scanner) incDirs() {
	s.mu.Lock()
	s.totalDirs++
	s.mu.Unlock()
}

func (s *scanner) checkHardlink(dev, ino uint64) bool {
	k := inodeKey{dev: dev, ino: ino}
	s.mu.Lock()
	_, exists := s.seenInodes[k]
	if !exists {
		s.seenInodes[k] = struct{}{}
	}
	s.mu.Unlock()
	return exists
}

func (s *scanner) scanDir(dirPath string, depth int) *DirNode {
	s.incDirs()

	entries, err := os.ReadDir(dirPath)
	if err != nil {
		s.incSkipped()
		return &DirNode{
			Name:  filepath.Base(dirPath),
			Path:  dirPath,
			IsDir: true,
		}
	}

	node := &DirNode{
		Name:  filepath.Base(dirPath),
		Path:  dirPath,
		IsDir: true,
	}
	if dirPath == "/" {
		node.Name = "/"
	}

	var (
		subMu    sync.Mutex
		wg       sync.WaitGroup
		children []*DirNode
	)

	for _, entry := range entries {
		name := entry.Name()
		fullPath := filepath.Join(dirPath, name)
		if _, skip := s.skipPaths[fullPath]; skip {
			s.incSkipped()
			continue
		}

		var st syscall.Stat_t
		if err := syscall.Lstat(fullPath, &st); err != nil {
			s.incSkipped()
			continue
		}

		// Skip symlinks (do not follow)
		if (st.Mode & syscall.S_IFMT) == syscall.S_IFLNK {
			continue
		}

		// Stay on same filesystem when --one-fs is enabled
		if s.oneFS && uint64(st.Dev) != s.rootDev {
			s.incSkipped()
			continue
		}

		if (st.Mode & syscall.S_IFMT) == syscall.S_IFDIR {
			// Try to acquire a worker slot for parallel scan; otherwise run inline to avoid deadlock
			select {
			case s.sem <- struct{}{}:
				wg.Add(1)
				go func(p string, d int) {
					defer func() {
						<-s.sem
						wg.Done()
					}()
					child := s.scanDir(p, d)
					subMu.Lock()
					node.Bytes += child.Bytes
					node.FileCount += child.FileCount
					if depth < s.maxDepth {
						children = append(children, child)
					}
					subMu.Unlock()
				}(fullPath, depth+1)
			default:
				child := s.scanDir(fullPath, depth+1)
				subMu.Lock()
				node.Bytes += child.Bytes
				node.FileCount += child.FileCount
				if depth < s.maxDepth {
					children = append(children, child)
				}
				subMu.Unlock()
			}
			continue
		}

		// Regular file: deduplicate hardlinks (only track when Nlink > 1 to save RAM)
		if st.Nlink > 1 {
			if s.checkHardlink(uint64(st.Dev), uint64(st.Ino)) {
				continue
			}
		}

		// Use real allocated disk blocks (Blocks * 512), fallback to logical Size if 0
		allocBytes := int64(st.Blocks) * 512
		if allocBytes == 0 && st.Size > 0 {
			allocBytes = st.Size
		}

		modTime := time.Unix(st.Mtim.Sec, st.Mtim.Nsec)
		s.recordFile(fullPath, allocBytes, modTime)

		subMu.Lock()
		node.Bytes += allocBytes
		node.FileCount++
		if depth < s.maxDepth {
			children = append(children, &DirNode{
				Name:      name,
				Path:      fullPath,
				Bytes:     allocBytes,
				FileCount: 1,
				IsDir:     false,
			})
		}
		subMu.Unlock()
	}

	wg.Wait()

	if depth < s.maxDepth && len(children) > 0 {
		sort.Slice(children, func(i, j int) bool {
			return children[i].Bytes > children[j].Bytes
		})
		// Cap children per node at 100 to keep JSON compact on directories with 50k entries
		if len(children) > 100 {
			children = children[:100]
		}
		node.Children = children
	}

	return node
}

func main() {
	rootPath := flag.String("path", "/", "Root directory path to scan")
	topN := flag.Int("top", 50, "Number of largest files to return")
	maxDepth := flag.Int("depth", 2, "Directory tree depth to include in JSON")
	workers := flag.Int("workers", 8, "Max concurrent directory workers (1..16)")
	oneFS := flag.Bool("one-fs", true, "Stay on the same filesystem (skip virtual/remote mounts)")
	flag.Parse()

	cleanRoot := filepath.Clean(strings.TrimSpace(*rootPath))
	if cleanRoot == "" {
		cleanRoot = "/"
	}
	if *workers < 1 {
		*workers = 1
	}
	if *workers > 16 {
		*workers = 16
	}
	if *topN < 0 {
		*topN = 0
	}
	if *topN > 200 {
		*topN = 200
	}
	if *maxDepth < 1 {
		*maxDepth = 1
	}
	if *maxDepth > 4 {
		*maxDepth = 4
	}

	var rootStat syscall.Stat_t
	if err := syscall.Lstat(cleanRoot, &rootStat); err != nil {
		fmt.Fprintf(os.Stderr, "lstat %s failed: %v\n", cleanRoot, err)
		os.Exit(1)
	}

	start := time.Now()
	sc := &scanner{
		rootDev:  uint64(rootStat.Dev),
		oneFS:    *oneFS,
		topN:     *topN,
		maxDepth: *maxDepth,
		sem:      make(chan struct{}, *workers),
		skipPaths: map[string]struct{}{
			"/proc": {},
			"/sys":  {},
			"/dev":  {},
			"/run":  {},
		},
		seenInodes: make(map[inodeKey]struct{}, 4096),
		topHeap:    make(fileMinHeap, 0, *topN),
	}

	rootNode := sc.scanDir(cleanRoot, 0)

	topFiles := make([]FileEntry, len(sc.topHeap))
	copy(topFiles, sc.topHeap)
	sort.Slice(topFiles, func(i, j int) bool {
		return topFiles[i].Size > topFiles[j].Size
	})

	children := rootNode.Children
	if children == nil {
		children = make([]*DirNode, 0)
	}

	report := ScanReport{
		RootPath:     cleanRoot,
		TotalBytes:   rootNode.Bytes,
		TotalFiles:   sc.totalFiles,
		TotalDirs:    sc.totalDirs,
		SkippedCount: sc.skippedCount,
		DurationMs:   time.Since(start).Milliseconds(),
		Children:     children,
		TopFiles:     topFiles,
	}

	enc := json.NewEncoder(os.Stdout)
	if err := enc.Encode(report); err != nil {
		fmt.Fprintf(os.Stderr, "encode json failed: %v\n", err)
		os.Exit(1)
	}
}
