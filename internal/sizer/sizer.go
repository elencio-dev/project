// Package sizer mede o espaço REAL em disco de uma árvore de arquivos.
//
// Conta blocos alocados (não o tamanho lógico) e conta cada arquivo com
// hardlinks uma só vez, como o `du`. Não segue links simbólicos.
package sizer

import (
	"context"
	"io/fs"
	"path/filepath"
	"syscall"
)

type inode struct{ dev, ino uint64 }

// Size devolve os bytes alocados sob root. Entradas ilegíveis são ignoradas
// (o valor pode então ser um pouco menor que o real), mas o contexto cancela a medição.
func Size(ctx context.Context, root string) (int64, error) {
	var total int64
	seen := map[inode]struct{}{}
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if cerr := ctx.Err(); cerr != nil {
			return cerr
		}
		if err != nil {
			return nil // sem permissão ou arquivo sumiu: segue em frente
		}
		info, err := d.Info()
		if err != nil {
			return nil
		}
		st, ok := info.Sys().(*syscall.Stat_t)
		if !ok {
			total += info.Size()
			return nil
		}
		if !info.IsDir() && st.Nlink > 1 {
			k := inode{uint64(st.Dev), uint64(st.Ino)}
			if _, dup := seen[k]; dup {
				return nil
			}
			seen[k] = struct{}{}
		}
		total += st.Blocks * 512
		return nil
	})
	return total, err
}
