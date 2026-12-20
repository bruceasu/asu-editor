// Command linux-plugins assembles portable Linux plugin payloads from pinned Alpine packages.
package main

import (
	"archive/tar"
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

type alpinePackage struct {
	repo, name, version, amd64, arm64 string
}

// Pinned packages and digests come from the official Alpine v3.22 repository.
var packages = []alpinePackage{
	{"main", "coreutils", "9.7-r1", "f560dcf395e376abbfaf8fccd913d7260100975818c6cb9094832c13c75321c8", "21f18340e86ad91c716594d64401e329cb2d3e081ee1530d231bc75f63d7f0f3"},
	{"main", "diffutils", "3.12-r0", "6ac2404adcea38557cf45668261cc36a83358aae037df8ce22bf5d301be6e986", "518bf86b8087b59aee88dbb1e331ae487d4c5af45510b26656768d926f42bf31"},
	{"main", "musl", "1.2.5-r13", "359890bc7c4dc5fee7a85192de60a471c987e4664767288578beca60a44db2c8", "d616c430bcbe0bf452b7f6ea2669f2cad14e85644a7599f4f495115d021742ef"},
	{"main", "jansson", "2.14.1-r0", "7fde81421482507163410715a7ef7d7df6a091870edab855c24e8f6fc84e3e2d", "f57c3bceb823add72ee0ccbf17aa7fc98596ff9eb0c11d0e5a2c28260ea87dcd"},
	{"main", "yaml", "0.2.5-r2", "8662fcfd60acc67d6e79866a46a6c01688efea3abd16e709117164e9c29147e5", "738ca180c93b3d0180d4aa1b6afb1915407c449db443f6763fd6cead69e3712c"},
	{"main", "libgcc", "14.2.0-r6", "04f3467bc967e705221a843fe4d3de5850db826e571686e0c0ed453d38cb5c59", "ba1835eec3ad8a120efd3d5020e561d53553a0513763a08f509e3ce6d4baa9ca"},
	{"main", "libstdc++", "14.2.0-r6", "939f7c99898f3e8154207a17f4acbe8bc40437e1bb1b43f5525620ca9e452a2e", "0d2f054057a4f932e985a129eccb79908b40964185139a0a609aed3032aba064"},
	{"main", "acl-libs", "2.3.2-r1", "83c35935dcc0d592f65bc4626cec243b2c5f1a0a3d3e1361f10c4bb221a941f1", "373be0917b78687e94e813ad1a5afdddb798fed414e23566eb237effdcecaeea"},
	{"main", "libattr", "2.5.2-r2", "1e2331a0e828bd5c61dd45b321ae2b88b9eceae5732100fd95270fe9981bff21", "8183dcc2924677e78ce1e25e087fc71113c66801939fdbfcbc36e2811242a4dd"},
	{"main", "libcrypto3", "3.5.10-r0", "762d658b351f5854816a2586af41b0f260797359208c29bf211aabf592829ae9", "a22ab2d4e0413ea6ac2d2050b84c7ac609b581d1ecdb3abbc86a350c5fc37c64"},
	{"main", "utmps-libs", "0.1.3.1-r0", "3d1b9714c720828355c2b231fa188791f2b3e5dc26999681765d5adbbf951989", "dbc6a9bd1d1899074b60ada4ad7e8d3ce6eaabb5d9e3ff532c27d78c82d38a40"},
	{"main", "skalibs-libs", "2.14.4.0-r0", "b00cb52d7c9c1309b2c2a11b654162ebabd728cf61898326aeffb39f2a27240a", "cf56900eea79347e8ccdaccb2917a19dae138d1eb083b4b80f85ea1bd73998be"},
	{"community", "ctags", "6.1.20241117.0-r0", "e73249bd4aa50bffedeaea82fc63cdccf261f9782eccdaeed1b20d976a7281f5", "4b450ae6cd64d497f59b71ef7eb3218b65233c6d0be9d3eaed1a7ce0cb9c14ca"},
	{"community", "libmarisa", "0.2.6-r7", "0384c094dd10eea5e9eaaeec121ea8aa0d3c585944b35eb6f48e991407ebf48d", "650c44f2296362d3d4c267b90392e301f7b776f565a9979ab6dd2239d5b0c252"},
	{"community", "opencc", "1.1.9-r1", "2a2403334a3714c08801c148009dfe1a37e5780f82d0350a4db5df457777c120", "74ebd9fd75789b0059f4d985f86adfcb0ead62051c84b7086a14e0a173dab727"},
	{"community", "opencc-libs", "1.1.9-r1", "c85b7c22b4c6986f331a88868852abb5307ae1856776175e5a0e0cc96a64f06b", "5ef6f7d8a722a3edfb715256c751da135897f6d6c84774e6f7a3ef49e26634be"},
}

type entry struct {
	data []byte
	link string
}

func main() {
	if len(os.Args) != 3 || (os.Args[1] != "amd64" && os.Args[1] != "arm64") {
		fmt.Fprintln(os.Stderr, "usage: go run ./tools/linux-plugins <amd64|arm64> <output-plugins-directory>")
		os.Exit(2)
	}
	if err := build(os.Args[1], os.Args[2]); err != nil {
		fmt.Fprintln(os.Stderr, "Linux plugins:", err)
		os.Exit(1)
	}
}

func build(arch, output string) error {
	alpineArch := "x86_64"
	if arch == "arm64" {
		alpineArch = "aarch64"
	}
	files := map[string]entry{}
	for _, pkg := range packages {
		data, err := download(pkg, arch, alpineArch)
		if err != nil {
			return err
		}
		if err := extract(data, files); err != nil {
			return fmt.Errorf("%s: %w", pkg.name, err)
		}
	}
	platform := "linux-" + arch
	runtimeDir := filepath.Join(output, "runtime", platform)
	for name := range files {
		var target string
		switch {
		case name == "bin/coreutils":
			target = filepath.Join(runtimeDir, "bin", "sort")
		case name == "usr/bin/diff" || name == "usr/bin/ctags" || name == "usr/bin/opencc":
			target = filepath.Join(runtimeDir, "bin", path.Base(name))
		case (path.Dir(name) == "lib" || path.Dir(name) == "usr/lib") && strings.Contains(path.Base(name), ".so"):
			target = filepath.Join(runtimeDir, "lib", path.Base(name))
		case strings.HasPrefix(name, "usr/share/opencc/"):
			target = filepath.Join(output, "opencc", platform, "share", "opencc", filepath.FromSlash(strings.TrimPrefix(name, "usr/share/opencc/")))
		default:
			continue
		}
		data, err := resolve(files, name)
		if err != nil {
			return err
		}
		if err := write(target, data, 0755); err != nil {
			return err
		}
	}
	for _, id := range []string{"opencc", "sort", "diff", "ctags"} {
		if _, err := os.Stat(filepath.Join(runtimeDir, "bin", id)); err != nil {
			return fmt.Errorf("missing %s executable: %w", id, err)
		}
		manifest, err := os.ReadFile(filepath.Join("plugins", id, "plugin.json"))
		if err != nil {
			return err
		}
		if err := write(filepath.Join(output, id, "plugin.json"), manifest, 0644); err != nil {
			return err
		}
		wrapper := "#!/bin/sh\nset -eu\nhere=$(CDPATH='' cd -- \"$(dirname -- \"$0\")\" && pwd -P)\nruntime=\"$here/../../runtime/" + platform + "\"\nexec \"$runtime/lib/ld-musl-" + alpineArch + ".so.1\" --library-path \"$runtime/lib\" \"$runtime/bin/" + id + "\" \"$@\"\n"
		if err := write(filepath.Join(output, id, platform, id), []byte(wrapper), 0755); err != nil {
			return err
		}
	}
	for _, required := range []string{"s2t.json", "t2s.json", "s2hk.json", "s2tw.json", "s2twp.json"} {
		if _, err := os.Stat(filepath.Join(output, "opencc", platform, "share", "opencc", required)); err != nil {
			return fmt.Errorf("missing OpenCC configuration %s: %w", required, err)
		}
	}
	return nil
}

func download(pkg alpinePackage, arch, alpineArch string) ([]byte, error) {
	digest := pkg.amd64
	if arch == "arm64" {
		digest = pkg.arm64
	}
	filename := pkg.name + "-" + pkg.version + ".apk"
	cache := filepath.Join("plugins", ".linux-cache", alpineArch, filename)
	verify := func(data []byte) bool {
		sum := sha256.Sum256(data)
		return hex.EncodeToString(sum[:]) == digest
	}
	if data, err := os.ReadFile(cache); err == nil && verify(data) {
		return data, nil
	}
	url := "https://dl-cdn.alpinelinux.org/alpine/v3.22/" + pkg.repo + "/" + alpineArch + "/" + filename
	client := &http.Client{Timeout: 90 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s", url, resp.Status)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 64<<20))
	if err != nil {
		return nil, err
	}
	if !verify(data) {
		return nil, fmt.Errorf("%s does not match its pinned SHA-256", filename)
	}
	if err := write(cache, data, 0644); err != nil {
		return nil, err
	}
	return data, nil
}

func extract(data []byte, files map[string]entry) error {
	input := bufio.NewReader(bytes.NewReader(data))
	for {
		if _, err := input.Peek(1); errors.Is(err, io.EOF) {
			return nil
		} else if err != nil {
			return err
		}
		gz, err := gzip.NewReader(input)
		if err != nil {
			return err
		}
		gz.Multistream(false)
		archive := tar.NewReader(gz)
		for {
			header, err := archive.Next()
			if errors.Is(err, io.EOF) {
				break
			}
			if err != nil {
				return err
			}
			name := strings.TrimPrefix(header.Name, "./")
			if !strings.HasPrefix(name, "usr/share/opencc/") && name != "bin/coreutils" && name != "usr/bin/opencc" && name != "usr/bin/diff" && name != "usr/bin/ctags" && !((path.Dir(name) == "lib" || path.Dir(name) == "usr/lib") && strings.Contains(path.Base(name), ".so")) {
				continue
			}
			switch header.Typeflag {
			case tar.TypeReg, tar.TypeRegA:
				if header.Size > 64<<20 {
					return fmt.Errorf("oversized file %s", name)
				}
				content, err := io.ReadAll(archive)
				if err != nil {
					return err
				}
				files[name] = entry{data: content}
			case tar.TypeSymlink:
				files[name] = entry{link: path.Clean(path.Join(path.Dir(name), header.Linkname))}
			}
		}
		if _, err := io.Copy(io.Discard, gz); err != nil {
			return err
		}
		if err := gz.Close(); err != nil {
			return err
		}
	}
}

func resolve(files map[string]entry, name string) ([]byte, error) {
	for i := 0; i < 8; i++ {
		file, ok := files[name]
		if !ok {
			return nil, fmt.Errorf("missing package entry %s", name)
		}
		if file.link == "" {
			return file.data, nil
		}
		name = file.link
	}
	return nil, errors.New("too many package symlinks")
}

func write(name string, data []byte, mode fs.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(name), 0755); err != nil {
		return err
	}
	return os.WriteFile(name, data, mode)
}
