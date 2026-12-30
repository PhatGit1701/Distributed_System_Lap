package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

var allLabs = []string{
	"Lab_01", "Lab_02", "Lab_03", "Lab_04", "Lab_05", "Lab_06",
	"Lab_07", "Lab_08", "Lab_09", "Lab_10", "Lab_11", "Lab_12",
}

// main tổng hợp toàn bộ 12 thư mục Lab_01..Lab_12:
// - Không truyền tham số (`go run .`): chạy kiểm thử/mô phỏng lần lượt tất cả các Lab.
// - Truyền tên thư mục (`go run . Lab_04` hoặc `go run . Lab_01`): chạy trực tiếp bài Lab đó.
func main() {
	if len(os.Args) > 1 {
		target := os.Args[1]
		runCmd(target, "run", ".")
		return
	}

	fmt.Println("================================================================")
	fmt.Println("  TỔNG HỢP 12 BÀI LAB HỆ THỐNG PHÂN TÁN (Lab_01 -> Lab_12)")
	fmt.Println("================================================================")

	for _, lab := range allLabs {
		fmt.Printf("\n>>> [%s] <<<\n", lab)
		if lab == "Lab_01" {
			// Lab_01 là Web Server chạy liên tục ở cổng 8080 nên ở chế độ chạy tổng hợp sẽ gọi test xác minh;
			// muốn mở Web UI, chạy: go run . Lab_01 (hoặc mở Lab_01/main.go bấm Run).
			runCmd(lab, "test", "-v", "./...")
		} else {
			runCmd(lab, "run", ".")
		}
	}
}

func runCmd(dir string, args ...string) {
	absDir, err := filepath.Abs(dir)
	if err != nil {
		panic(err)
	}
	cmd := exec.Command("go", args...)
	cmd.Dir = absDir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "[ERROR] %s failed: %v\n", dir, err)
		os.Exit(1)
	}
}
