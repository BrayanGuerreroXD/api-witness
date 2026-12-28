package reader

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/BrayanGuerreroXD/api-witness/internal/project"
)

// settleTime is how old the newest file must be before a stamp is trusted: a
// file written twice within the resolution of its time keeps its stamp.
const settleTime = 2 * time.Second

// Stamp identifies the files that would be read by their names, sizes and
// modification times, without opening any. While it stays equal, the files are
// taken to be unchanged. settled is false when a file changed so recently that
// the stamp must not be remembered.
func Stamp(ctx context.Context, root *project.Root, opts Options) (stamp string, settled bool, err error) {
	paths, _, err := walk(ctx, root, opts)
	if err != nil {
		return "", false, err
	}
	infos := make([]fs.FileInfo, len(paths))
	forEach(ctx, len(paths), func(i int) {
		infos[i], _ = os.Stat(filepath.Join(root.Dir(), filepath.FromSlash(paths[i])))
	})
	if err := ctx.Err(); err != nil {
		return "", false, fmt.Errorf("stamp project: %w", err)
	}
	sum := sha256.New()
	settled = true
	for i, path := range paths {
		if infos[i] == nil {
			settled = false
			fmt.Fprintf(sum, "%s\x00\n", path)
			continue
		}
		settled = settled && time.Since(infos[i].ModTime()) > settleTime
		fmt.Fprintf(sum, "%s\x00%d\x00%d\n", path, infos[i].Size(), infos[i].ModTime().UnixNano())
	}
	return "stamp:" + hex.EncodeToString(sum.Sum(nil)), settled, nil
}
