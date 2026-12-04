package diskscan

import "testing"

func TestEmbeddedBinariesDecompress(t *testing.T) {
	for _, arch := range []string{"amd64", "arm64"} {
		data, name, err := decompressBinary(arch)
		if err != nil {
			t.Fatalf("decompress %s failed: %v", arch, err)
		}
		if len(data) < 500_000 {
			t.Fatalf("expected valid ELF binary for %s (%s), got %d bytes", arch, name, len(data))
		}
		// ELF magic header: 0x7F 'E' 'L' 'F'
		if data[0] != 0x7F || data[1] != 'E' || data[2] != 'L' || data[3] != 'F' {
			t.Fatalf("binary %s is not a valid Linux ELF executable", name)
		}
	}
}

func TestParseDiskOverview(t *testing.T) {
	sample := `x86_64
===DF===
Filesystem     Type     1B-blocks        Used   Available Capacity Mounted on
/dev/sda1      ext4  107374182400 85899345920 21474836480      80% /
tmpfs          tmpfs   8589934592     1048576  8588886016       1% /run
/dev/sdb1      xfs   214748364800 53687091200 161061273600     25% /data
===DOCKER_DF===
TYPE            TOTAL     ACTIVE    SIZE      RECLAIMABLE
Images          12        5         8.4GB     3.2GB (38%)
`
	ov := parseDiskOverview(sample)
	if ov.Arch != "amd64" {
		t.Fatalf("expected amd64, got %s", ov.Arch)
	}
	if len(ov.Partitions) != 2 {
		t.Fatalf("expected 2 real partitions (tmpfs skipped), got %d", len(ov.Partitions))
	}
	if ov.Partitions[0].MountPoint != "/" || ov.Partitions[0].UsePercent != 80 {
		t.Fatalf("unexpected partition 0: %+v", ov.Partitions[0])
	}
	if ov.DockerDFOutput == "" {
		t.Fatalf("expected docker df output")
	}
}
