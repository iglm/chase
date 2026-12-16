package connectors

// Nubes vía rclone, solo lectura: si el dueño ya configuró
// rclone (Google Drive, OneDrive, Dropbox, S3, etc. con
// `rclone config`), Chase lista remotos y carpetas sin pedir
// credenciales nuevas. Solo comandos de lectura (listremotes,
// lsf); nunca copy/move/delete/sync.

import (
	"context"
	"fmt"
	"regexp"
	"strings"
)

func rcloneEstado() string {
	if lookPath("rclone") == "" {
		return "instala rclone y corre «rclone config» una vez (Drive, OneDrive, Dropbox, S3…)"
	}
	return "rclone detectado: dime «lista mis nubes»"
}

var rcloneRemoteRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]*$`)

// RcloneRemotes lista los remotos configurados por el dueño.
func RcloneRemotes(ctx context.Context) ([]string, error) {
	return rcloneRemotes(ctx, execRunner)
}

func rcloneRemotes(ctx context.Context, run Runner) ([]string, error) {
	out, err := run(ctx, "rclone", "listremotes")
	if err != nil {
		return nil, fmt.Errorf("rclone no respondió: %w", err)
	}
	var remotes []string
	for _, line := range strings.Split(string(out), "\n") {
		name := strings.TrimSuffix(strings.TrimSpace(line), ":")
		if name != "" && rcloneRemoteRe.MatchString(name) {
			remotes = append(remotes, name)
		}
	}
	return remotes, nil
}

// RcloneList lista una carpeta de un remoto (solo lectura).
func RcloneList(ctx context.Context, remote, path string) ([]string, error) {
	return rcloneList(ctx, execRunner, remote, path)
}

func rcloneList(ctx context.Context, run Runner, remote, path string) ([]string, error) {
	if !rcloneRemoteRe.MatchString(remote) {
		return nil, fmt.Errorf("nombre de remoto rclone no válido: %q", remote)
	}
	path = strings.TrimSpace(path)
	if strings.HasPrefix(path, "-") || strings.Contains(path, "\n") {
		return nil, fmt.Errorf("ruta rclone no válida")
	}
	target := remote + ":" + path
	out, err := run(ctx, "rclone", "lsf", target, "--max-depth", "1")
	if err != nil {
		return nil, fmt.Errorf("rclone no pudo listar %s: %w", target, err)
	}
	var names []string
	for _, line := range strings.Split(string(out), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			names = append(names, line)
			if len(names) >= 200 {
				break
			}
		}
	}
	return names, nil
}
