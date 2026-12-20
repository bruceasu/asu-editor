# Linux plugin notices and source

The Linux release bundles the following Alpine Linux v3.22 packages. The exact
package versions and SHA-256 values used by the packaging tool are recorded in
`tools/linux-plugins/main.go`. Alpine's packaging recipes and their source URLs
are available from <https://gitlab.alpinelinux.org/alpine/aports/-/tree/3.22-stable>;
the package archives are available from <https://dl-cdn.alpinelinux.org/alpine/v3.22/>.

| Component | Package | License | Upstream source |
| --- | --- | --- | --- |
| GNU coreutils (sort) | coreutils | GPL-3.0-or-later | https://www.gnu.org/software/coreutils/ |
| GNU diffutils | diffutils | GPL-3.0-or-later | https://www.gnu.org/software/diffutils/ |
| Universal Ctags | ctags | GPL-2.0-or-later | https://github.com/universal-ctags/ctags |
| OpenCC | opencc, opencc-libs | Apache-2.0 | https://github.com/BYVoid/OpenCC |
| musl | musl | MIT | https://musl.libc.org/ |
| Jansson | jansson | MIT | https://github.com/akheron/jansson |
| LibYAML | yaml | MIT | https://github.com/yaml/libyaml |
| MARISA | libmarisa | BSD-2-Clause OR LGPL-2.1-or-later | https://github.com/s-yata/marisa-trie |
| GCC runtime libraries | libgcc, libstdc++ | GPL-2.0-or-later AND LGPL-2.1-or-later, with the applicable GCC runtime exceptions | https://gcc.gnu.org/ |
| ACL libraries | acl-libs | LGPL-2.1-or-later AND GPL-2.0-or-later | https://savannah.nongnu.org/projects/acl |
| Attribute libraries | libattr | LGPL-2.1-or-later | https://savannah.nongnu.org/projects/attr |
| OpenSSL | libcrypto3 | Apache-2.0 | https://www.openssl.org/ |
| skalibs | skalibs-libs | ISC | https://skarnet.org/software/skalibs/ |
| utmps | utmps-libs | ISC | https://skarnet.org/software/utmps/ |

The GPL and LGPL texts and the available upstream copyright and license notices
are included in this directory. The runtime libraries are separate files in
`plugins/runtime/` and can be replaced independently.
