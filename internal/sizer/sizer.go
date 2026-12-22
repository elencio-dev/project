// Package sizer mede o espaço em disco que volta ao apagar uma árvore de arquivos.
//
// Conta blocos alocados (não o tamanho lógico). Um arquivo com hardlinks só é
// contado, e uma única vez, quando todos os seus links estão dentro da árvore:
// se outro lugar ainda aponta para ele (store do pnpm, por exemplo), apagar aqui
// não libera nada. Não segue links simbólicos.
package sizer

import (
	"context"
	"io/fs"
	"path/filepath"
	"syscall"
)

type inode struct{ dev, ino uint64 }

// Size devolve os bytes que seriam liberados ao apagar root. Entradas ilegíveis são
// ignoradas (o valor pode então ser um pouco menor que o real); o contexto cancela a medição.
func Size(ctx context.Context, root string) (int64, error) {
	var total int64
	links := map[inode]uint64{} // quantos links de cada arquivo já apareceram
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
			links[k]++
			if links[k] != uint64(st.Nlink) {
				return nil
			}
		}
		total += st.Blocks * 512
		return nil
	})
	return total, err
}
