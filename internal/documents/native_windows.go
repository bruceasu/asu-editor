package documents

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode/utf16"

	"golang.org/x/sys/windows"
)

func powerShell(script string, variables ...string) ([]byte, error) {
	return powerShellContext(context.Background(), script, variables...)
}

func powerShellContext(ctx context.Context, script string, variables ...string) ([]byte, error) {
	units := utf16.Encode([]rune(script))
	data := make([]byte, 2*len(units))
	for i, unit := range units {
		binary.LittleEndian.PutUint16(data[2*i:], unit)
	}
	path := filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
	command := exec.CommandContext(ctx, path, "-NoProfile", "-STA", "-EncodedCommand", base64.StdEncoding.EncodeToString(data))
	command.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.CREATE_NO_WINDOW}
	command.Env = append(os.Environ(), variables...)
	output, err := command.Output()
	if err == nil {
		return output, nil
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		if exit.ExitCode() == 2 {
			return nil, errCancelled
		}
		if message := strings.TrimSpace(string(exit.Stderr)); message != "" {
			return nil, fmt.Errorf("%s", message)
		}
	}
	return nil, err
}

func nativeFileFeatures() (bool, bool) { return true, true }

func installedFontFamilies(ctx context.Context) ([]string, error) {
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	out, err := powerShellContext(ctx, `$ErrorActionPreference='Stop'
[Console]::OutputEncoding=[Text.UTF8Encoding]::new($false)
$names = @(
  try {
    Add-Type -AssemblyName System.Drawing
    $fonts = [System.Drawing.Text.InstalledFontCollection]::new()
    try { $fonts.Families | ForEach-Object { $_.Name } }
    finally { $fonts.Dispose() }
  } catch {}
  try {
    Add-Type -AssemblyName PresentationCore
    [Windows.Media.Fonts]::SystemFontFamilies | ForEach-Object { $_.Source }
    if ($env:LOCALAPPDATA) {
      $folder = Join-Path $env:LOCALAPPDATA 'Microsoft\Windows\Fonts'
      if (Test-Path -LiteralPath $folder -PathType Container) {
        $uri = [Uri]($folder + '\')
        [Windows.Media.Fonts]::GetFontFamilies($uri) | ForEach-Object { $_.FamilyNames.Values }
      }
    }
  } catch {}
)
$names = @($names | Where-Object { $_ } | Sort-Object -Unique)
if (!$names.Count) { throw 'No installed font families could be enumerated.' }
ConvertTo-Json -InputObject $names -Compress
`)
	if err != nil {
		return nil, err
	}
	var fonts []string
	err = json.Unmarshal(out, &fonts)
	return fonts, err
}

func configureToolProcess(command *exec.Cmd) {
	command.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.CREATE_NO_WINDOW}
}

func chooseFolder() (string, error) {
	output, err := powerShell(dialogSetup + `
$dialog=[System.Windows.Forms.FolderBrowserDialog]::new()
$dialog.Description='ASU Editor - Select a folder'
$dialog.ShowNewFolderButton=$false
try {
  if ($dialog.ShowDialog($owner) -ne 'OK') { exit 2 }
  ConvertTo-Json -InputObject $dialog.SelectedPath -Compress
} finally { $dialog.Dispose(); $owner.Dispose() }
`)
	if err != nil {
		return "", err
	}
	var path string
	err = json.Unmarshal(output, &path)
	return path, err
}

func lockWorkspaceFile(file *os.File) error {
	return windows.LockFileEx(windows.Handle(file.Fd()), windows.LOCKFILE_EXCLUSIVE_LOCK, 0, 1, 0, &windows.Overlapped{})
}

const dialogSetup = `$ErrorActionPreference='Stop'
[Console]::OutputEncoding=[Text.UTF8Encoding]::new($false)
Add-Type -AssemblyName System.Windows.Forms
$owner=[System.Windows.Forms.Form]::new()
$owner.TopMost=$true
$owner.ShowInTaskbar=$false
$owner.StartPosition='CenterScreen'
$owner.Opacity=0
$owner.Show()
`

func chooseOpenFiles() ([]string, error) {
	output, err := powerShell(dialogSetup + `
$dialog=[System.Windows.Forms.OpenFileDialog]::new()
$dialog.Multiselect=$true
$dialog.Filter='Text and source|*.md;*.markdown;*.txt;*.c;*.cc;*.cpp;*.h;*.hpp;*.java;*.py;*.js;*.mjs;*.cjs;*.ts;*.jsx;*.tsx;*.sql;*.sh;*.bat;*.cmd|All files|*.*'
$dialog.Title='ASU Editor - Open documents'
try {
  if ($dialog.ShowDialog($owner) -ne 'OK') { exit 2 }
  ConvertTo-Json -InputObject @($dialog.FileNames) -Compress
} finally { $dialog.Dispose(); $owner.Dispose() }
`)
	if err != nil {
		return nil, err
	}
	var paths []string
	err = json.Unmarshal(output, &paths)
	return paths, err
}

func chooseSaveFile(name, directory string, elevated bool) (string, error) {
	output, err := powerShell(dialogSetup+`
$dialog=[System.Windows.Forms.SaveFileDialog]::new()
$dialog.FileName=$env:ASU_DIALOG_NAME
$dialog.InitialDirectory=$env:ASU_DIALOG_DIR
$dialog.OverwritePrompt=$true
if ($env:ASU_DIALOG_ELEVATED -eq 'true') {
  if ($dialog.PSObject.Properties['CheckWriteAccess']) {
    $dialog.CheckWriteAccess=$false
  } else {
    $setOption=[System.Windows.Forms.FileDialog].GetMethod('SetOption',[Reflection.BindingFlags]'Instance,NonPublic')
    if ($null -ne $setOption) { [void]$setOption.Invoke($dialog,@([int]0x10000,$true)) }
  }
}
$dialog.Filter='Documents and source files|*.*'
$dialog.AddExtension=$false
$dialog.Title='ASU Editor - Save As'
try {
  if ($dialog.ShowDialog($owner) -ne 'OK') { exit 2 }
  ConvertTo-Json -InputObject $dialog.FileName -Compress
} finally { $dialog.Dispose(); $owner.Dispose() }
`, "ASU_DIALOG_NAME="+name, "ASU_DIALOG_DIR="+directory, "ASU_DIALOG_ELEVATED="+strconv.FormatBool(elevated))
	if err != nil {
		return "", err
	}
	var path string
	err = json.Unmarshal(output, &path)
	return path, err
}

func confirmElevatedSave(path string) error {
	_, err := powerShell(dialogSetup+`
try {
  $text="Save this file with administrator permissions?" + [Environment]::NewLine + $env:ASU_SAVE_TARGET
  if ([System.Windows.Forms.MessageBox]::Show($owner,$text,'ASU Editor',[System.Windows.Forms.MessageBoxButtons]::OKCancel,[System.Windows.Forms.MessageBoxIcon]::Question) -ne 'OK') { exit 2 }
} finally { $owner.Dispose() }
`, "ASU_SAVE_TARGET="+path)
	return err
}

func runElevatedHelper(exe, job string) error {
	_, err := powerShell(`
$ErrorActionPreference='Stop'
[Console]::OutputEncoding=[Text.UTF8Encoding]::new($false)
try {
  $arguments='--write-elevated "'+$env:ASU_SAVE_JOB+'"'
  $process=Start-Process -FilePath $env:ASU_SAVE_EXE -ArgumentList $arguments -Verb RunAs -WindowStyle Hidden -Wait -PassThru
  if ($process.ExitCode -ne 0) { throw 'Elevated save failed. Check the destination and try again.' }
} catch {
  $e=$_.Exception
  while ($null -ne $e) {
    if ($e -is [ComponentModel.Win32Exception] -and $e.NativeErrorCode -eq 1223) { exit 2 }
    $e=$e.InnerException
  }
  throw
}
`, "ASU_SAVE_EXE="+exe, "ASU_SAVE_JOB="+job)
	return err
}

func renameDocument(source, target string) error {
	from, err := windows.UTF16PtrFromString(source)
	if err != nil {
		return err
	}
	to, err := windows.UTF16PtrFromString(target)
	if err != nil {
		return err
	}
	return windows.MoveFile(from, to)
}

func preserveFileAccess(source, target string, _ os.FileInfo) error {
	descriptor, err := windows.GetNamedSecurityInfo(source, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		return err
	}
	dacl, _, err := descriptor.DACL()
	if err != nil {
		return err
	}
	control, _, err := descriptor.Control()
	if err != nil {
		return err
	}
	security := windows.SECURITY_INFORMATION(windows.DACL_SECURITY_INFORMATION)
	if control&windows.SE_DACL_PROTECTED != 0 {
		security |= windows.PROTECTED_DACL_SECURITY_INFORMATION
	}
	return windows.SetNamedSecurityInfo(target, windows.SE_FILE_OBJECT, security, nil, nil, dacl, nil)
}
