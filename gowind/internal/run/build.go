package run

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/tx7do/go-wind-toolkit/gowind/internal/pkg"
)

// buildTimeout 单次服务构建的超时上限,防止 go build 挂死整个 CLI。
const buildTimeout = 10 * time.Minute

// resolveOutputPath 服务二进制产物路径:<serviceDir>/bin/<name>,GOOS=windows
// 追加 .exe。run 与 watch 的热重载共用同一命名规则(原为 build 命令与 run
// 共用的 ResolveOutputPath,build 命令移除后收敛为 run 包私有)。
func resolveOutputPath(name string, serviceDir string) (string, error) {
	outDir := filepath.Join(serviceDir, "bin")
	absDir, err := filepath.Abs(outDir)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(absDir, 0o755); err != nil {
		return "", err
	}

	binary := name
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	return filepath.Join(absDir, binary), nil
}

// buildBinary 编译服务主程序为独立二进制(原生平台)。输出路径须为绝对路径。
func buildBinary(ctx context.Context, serviceDir string, outPath string) error {
	g := pkg.NewGoCmdWithTimeout(serviceDir, buildTimeout)
	return g.Run(ctx, "build", "-o", outPath, "./cmd/server")
}
