package documents

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
)

func nativeFileFeatures() (bool, bool) {
	if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		return false, false
	}
	_, zenity := exec.LookPath("zenity")
	_, kdialog := exec.LookPath("kdialog")
	_, pkexec := exec.LookPath("pkexec")
	return zenity == nil || kdialog == nil, pkexec == nil
}

func installedFontFamilies(ctx context.Context) ([]string, error) {
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "fc-list", `--format=%{family}\n`).Output()
	if err != nil {
		return nil, err
	}
	fonts := []string{}
	for _, family := range strings.FieldsFunc(string(out), func(r rune) bool { return r == '\n' || r == ',' }) {
		if family = strings.TrimSpace(family); family != "" {
			fonts = append(fonts, family)
		}
	}
	return fonts, nil
}

func chooseFolder() (string, error) {
	if zenity, err := exec.LookPath("zenity"); err == nil {
		return dialogOutput(exec.Command(zenity, "--file-selection", "--directory", "--title=ASU Editor - Select a folder"))
	}
	return dialogOutput(exec.Command("kdialog", "--getexistingdirectory", ".", "--title", "ASU Editor - Select a folder"))
}

func lockWorkspaceFile(file *os.File) error {
	for {
		err := unix.Flock(int(file.Fd()), unix.LOCK_EX)
		if err != unix.EINTR {
			return err
		}
	}
}

func dialogOutput(command *exec.Cmd) (string, error) {
	output, err := command.Output()
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) && exit.ExitCode() == 1 && len(exit.Stderr) == 0 {
			return "", errCancelled
		}
		if errors.As(err, &exit) && len(exit.Stderr) > 0 {
			return "", errors.New(strings.TrimSpace(string(exit.Stderr)))
		}
		return "", err
	}
	return strings.TrimSuffix(string(output), "\n"), nil
}

func chooseOpenFiles() ([]string, error) {
	if zenity, err := exec.LookPath("zenity"); err == nil {
		output, err := dialogOutput(exec.Command(zenity, "--file-selection", "--multiple", "--separator=\x1f", "--title=ASU Editor - Open documents"))
		if err != nil {
			return nil, err
		}
		return strings.Split(output, "\x1f"), nil
	}
	output, err := dialogOutput(exec.Command("kdialog", "--getopenfilename", ".", "*|All files", "--multiple", "--separate-output", "--title", "ASU Editor - Open documents"))
	if err != nil {
		return nil, err
	}
	return strings.Split(output, "\n"), nil
}

func chooseSaveFile(name, directory string, _ bool) (string, error) {
	initial, err := filepath.Abs(filepath.Join(directory, name))
	if err != nil {
		return "", err
	}
	if zenity, err := exec.LookPath("zenity"); err == nil {
		return dialogOutput(exec.Command(zenity, "--file-selection", "--save", "--confirm-overwrite", "--filename="+initial, "--title=ASU Editor - Save As"))
	}
	path, err := dialogOutput(exec.Command("kdialog", "--getsavefilename", initial, "", "--title", "ASU Editor - Save As"))
	if err != nil {
		return "", err
	}
	if _, err := os.Lstat(path); err == nil {
		if err := exec.Command("kdialog", "--title", "ASU Editor - Save As", "--yesno", "Replace this file?\n"+path).Run(); err != nil {
			return "", errCancelled
		}
	}
	return path, nil
}

func confirmElevatedSave(path string) error {
	message := "Save this file with administrator permissions?\n" + path
	var command *exec.Cmd
	if zenity, err := exec.LookPath("zenity"); err == nil {
		command = exec.Command(zenity, "--question", "--no-markup", "--title=ASU Editor", "--text="+message)
	} else {
		command = exec.Command("kdialog", "--title", "ASU Editor", "--yesno", message)
	}
	_, err := dialogOutput(command)
	return err
}

func runElevatedHelper(exe, job string) error {
	output, err := exec.Command("pkexec", exe, "--write-elevated", job).CombinedOutput()
	if err == nil {
		return nil
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) && (exit.ExitCode() == 126 || exit.ExitCode() == 127) {
		return errCancelled
	}
	return fmt.Errorf("elevated save failed: %w %s", err, strings.TrimSpace(string(output)))
}

func renameDocument(source, target string) error {
	return os.NewSyscallError("rename", unix.Renameat2(unix.AT_FDCWD, source, unix.AT_FDCWD, target, unix.RENAME_NOREPLACE))
}

func preserveFileAccess(source, target string, info os.FileInfo) error {
	old, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return errors.New("could not determine the original file ownership")
	}
	if err := os.Chown(target, int(old.Uid), int(old.Gid)); err != nil {
		return err
	}
	const aclName = "system.posix_acl_access"
	size, err := unix.Getxattr(source, aclName, nil)
	if errors.Is(err, unix.ENODATA) || errors.Is(err, unix.ENOTSUP) {
		return nil
	}
	if err != nil {
		return err
	}
	acl := make([]byte, size)
	size, err = unix.Getxattr(source, aclName, acl)
	if err != nil {
		return err
	}
	return unix.Setxattr(target, aclName, acl[:size], 0)
}
