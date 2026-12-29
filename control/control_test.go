/* {{{ Copyright (c) Paul R. Tagliamonte <paultag@debian.org>, 2015
 *
 * Permission is hereby granted, free of charge, to any person obtaining a copy
 * of this software and associated documentation files (the "Software"), to deal
 * in the Software without restriction, including without limitation the rights
 * to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
 * copies of the Software, and to permit persons to whom the Software is
 * furnished to do so, subject to the following conditions:
 *
 * The above copyright notice and this permission notice shall be included in
 * all copies or substantial portions of the Software.
 *
 * THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
 * IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
 * FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
 * AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
 * LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
 * OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
 * THE SOFTWARE. }}} */

package control_test

import (
	"bufio"
	"strings"
	"testing"

	"pault.ag/go/debian/control"
)

/*
 *
 */

func TestDependencyControlParse(t *testing.T) {
	// Test Control {{{
	reader := bufio.NewReader(strings.NewReader(`Source: fbautostart
Section: misc
Priority: optional
Maintainer: Paul Tagliamonte <paultag@ubuntu.com>
Build-Depends: debhelper (>= 9)
Standards-Version: 3.9.3
Homepage: https://launchpad.net/fbautostart
Vcs-Git: git://git.debian.org/collab-maint/fbautostart.git
Vcs-Browser: http://git.debian.org/?p=collab-maint/fbautostart.git

Package: fbautostart
Architecture: any
Depends: ${shlibs:Depends}, ${misc:Depends}
Description: XDG compliant autostarting app for Fluxbox
 The fbautostart app was designed to have little to no overhead, while
 still maintaining the needed functionality of launching applications
 according to the XDG spec.
 .
 This package contains support for GNOME and KDE.
`))
	// }}}
	c, err := control.ParseControl(reader, "")
	isok(t, err)
	assert(t, c != nil)
	assert(t, len(c.Binaries) == 1)

	assert(t, c.Source.Maintainer == "Paul Tagliamonte <paultag@ubuntu.com>")
	assert(t, c.Source.Source == "fbautostart")

	depends := c.Source.BuildDepends

	assert(t, len(c.Source.Maintainers()) == 1)
	assert(t, len(c.Source.Uploaders) == 0)

	assert(t, len(c.Source.BuildDepends.Relations) == 1)
	assert(t, len(c.Source.BuildDependsIndep.Relations) == 0)
	assert(t, len(c.Source.BuildConflicts.Relations) == 0)
	assert(t, len(c.Source.BuildConflictsIndep.Relations) == 0)

	assert(t, depends.Relations[0].Possibilities[0].Name == "debhelper")
	assert(t, depends.Relations[0].Possibilities[0].Version.Number == "9")
	assert(t, depends.Relations[0].Possibilities[0].Version.Operator == ">=")

	assert(t, len(c.Binaries[0].Architectures) == 1)

	assert(t, c.Binaries[0].Architectures[0].CPU == "any")
	assert(t, c.Binaries[0].Package == "fbautostart")
}

func TestSourceBuildDependsArchAndConflictsArch(t *testing.T) {
	// Test Control {{{
	reader := bufio.NewReader(strings.NewReader(`Source: example
Section: misc
Priority: optional
Maintainer: Paul Tagliamonte <paultag@ubuntu.com>
Build-Depends: debhelper (>= 9)
Build-Depends-Arch: gcc-multilib
Build-Depends-Indep: texinfo
Build-Conflicts: r-base-core
Build-Conflicts-Arch: clang
Build-Conflicts-Indep: docbook-xml

Package: example
Architecture: any
Description: example
`))
	// }}}
	c, err := control.ParseControl(reader, "")
	isok(t, err)
	assert(t, c != nil)

	assert(t, len(c.Source.BuildDepends.Relations) == 1)
	assert(t, c.Source.BuildDepends.Relations[0].Possibilities[0].Name == "debhelper")

	assert(t, len(c.Source.BuildDependsArch.Relations) == 1)
	assert(t, c.Source.BuildDependsArch.Relations[0].Possibilities[0].Name == "gcc-multilib")

	assert(t, len(c.Source.BuildDependsIndep.Relations) == 1)
	assert(t, c.Source.BuildDependsIndep.Relations[0].Possibilities[0].Name == "texinfo")

	assert(t, len(c.Source.BuildConflicts.Relations) == 1)
	assert(t, c.Source.BuildConflicts.Relations[0].Possibilities[0].Name == "r-base-core")

	assert(t, len(c.Source.BuildConflictsArch.Relations) == 1)
	assert(t, c.Source.BuildConflictsArch.Relations[0].Possibilities[0].Name == "clang")

	assert(t, len(c.Source.BuildConflictsIndep.Relations) == 1)
	assert(t, c.Source.BuildConflictsIndep.Relations[0].Possibilities[0].Name == "docbook-xml")
}

func TestMaintainersParse(t *testing.T) {
	// Test Control {{{
	reader := bufio.NewReader(strings.NewReader(`Source: fbautostart
Section: misc
Priority: optional
Maintainer: Paul Tagliamonte <paultag@ubuntu.com>
Uploaders: John Doe <jdoe@example.com>,
 Foo Bar <fnord@baz.fnord>
Build-Depends: debhelper (>= 9)
Standards-Version: 3.9.3
Homepage: https://launchpad.net/fbautostart
Vcs-Git: git://git.debian.org/collab-maint/fbautostart.git
Vcs-Browser: http://git.debian.org/?p=collab-maint/fbautostart.git

Package: fbautostart
Architecture: any
Depends: ${shlibs:Depends}, ${misc:Depends}, test
Description: XDG compliant autostarting app for Fluxbox
 The fbautostart app was designed to have little to no overhead, while
 still maintaining the needed functionality of launching applications
 according to the XDG spec.
 .
 This package contains support for GNOME and KDE.

Package: fbautostart-foo
Architecture: amd64 sparc kfreebsd-any
Depends: ${shlibs:Depends}, ${misc:Depends}, test
Description: XDG compliant autostarting app for Fluxbox
 The fbautostart app was designed to have little to no overhead, while
 still maintaining the needed functionality of launching applications
 according to the XDG spec.
 .
 This package contains support for GNOME and KDE.
`))
	// }}}
	c, err := control.ParseControl(reader, "")
	isok(t, err)
	assert(t, c != nil)
	assert(t, len(c.Binaries) == 2)
	assert(t, len(c.Source.Maintainers()) == 3)

	arches := c.Binaries[1].Architectures
	assert(t, len(arches) == 3)
}

func TestConffilesControlParse(t *testing.T) {
	// Test Control {{{
	reader := bufio.NewReader(strings.NewReader(`Source: fbautostart
Section: misc
Priority: optional
Maintainer: Paul Tagliamonte <paultag@ubuntu.com>
Build-Depends: debhelper (>= 9)
Standards-Version: 3.9.3
Homepage: https://launchpad.net/fbautostart
Vcs-Git: git://git.debian.org/collab-maint/fbautostart.git
Vcs-Browser: http://git.debian.org/?p=collab-maint/fbautostart.git

Package: fbautostart
Architecture: any
Depends: ${shlibs:Depends}, ${misc:Depends}
Conffiles:
 /etc/misc/foo c95db2aeebde025e0fa7f60a25587efe
 /etc/misc/bar db44b9cbb80456bc68c1225ee9e38fcb
Description: XDG compliant autostarting app for Fluxbox
 The fbautostart app was designed to have little to no overhead, while
 still maintaining the needed functionality of launching applications
 according to the XDG spec.
 .
 This package contains support for GNOME and KDE.
`))
	// }}}
	c, err := control.ParseControl(reader, "")
	isok(t, err)
	assert(t, c != nil)
	assert(t, len(c.Binaries) == 1)

	assert(t, len(c.Binaries[0].Conffiles) == 2)
	assert(t, c.Binaries[0].Conffiles[0].Algorithm == "md5")
	assert(t, c.Binaries[0].Conffiles[0].Filename == "/etc/misc/foo")
	assert(t, c.Binaries[0].Conffiles[0].Hash == "c95db2aeebde025e0fa7f60a25587efe")

	assert(t, c.Binaries[0].Conffiles[1].Algorithm == "md5")
	assert(t, c.Binaries[0].Conffiles[1].Filename == "/etc/misc/bar")
	assert(t, c.Binaries[0].Conffiles[1].Hash == "db44b9cbb80456bc68c1225ee9e38fcb")
}

func TestConffilesStatusFlags(t *testing.T) {
	const hash = "aa6f407b6895c130f2809755373e739f"
	for _, flags := range []string{"obsolete", "remove-on-upgrade", "obsolete remove-on-upgrade"} {
		t.Run(flags, func(t *testing.T) {
			line := "/etc/misc/foo " + hash + " " + flags
			var pkg control.BinaryParagraph
			isok(t, control.Unmarshal(&pkg, strings.NewReader("Conffiles:\n "+line+"\n")))
			assert(t, len(pkg.Conffiles) == 1)
			file := pkg.Conffiles[0]
			assert(t, file.Filename == "/etc/misc/foo")
			assert(t, file.Algorithm == "md5" && file.Hash == hash)
			assert(t, strings.TrimSpace(pkg.Values["Conffiles"]) == line)
		})
	}
}

func TestMD5ChecksumNamedObsolete(t *testing.T) {
	const hash = "aa6f407b6895c130f2809755373e739f"
	var file control.MD5FileHash
	isok(t, file.UnmarshalControl(hash+" 42 obsolete"))
	assert(t, file.Hash == hash && file.Size == 42 && file.Filename == "obsolete")
}

func TestBinaryParagraphParse(t *testing.T) {
	// Test Control {{{
	reader := bufio.NewReader(strings.NewReader(`Source: abc

Package: libabc
Architecture: any
Priority: optional
Section: libs
Essential: yes
Description: abc description
 test
 .
 a:
  * b
Depends: d
Recommends: rec
Suggests: s
Enhances: e
Pre-Depends: pd
Breaks: b
Conflicts: c
Replaces: rep
Provides: p
Built-Using: bu

Package: abc

Package: abc-essential-no
Essential: no
`))
	// }}}
	c, err := control.ParseControl(reader, "")
	isok(t, err)
	assert(t, c != nil)
	assert(t, len(c.Binaries) == 3)

	assert(t, c.Binaries[0].Package == "libabc")
	assert(t, len(c.Binaries[0].Architectures) == 1)
	assert(t, c.Binaries[0].Architectures[0].String() == "any")
	assert(t, c.Binaries[0].Priority == "optional")
	assert(t, c.Binaries[0].Section == "libs")
	assert(t, c.Binaries[0].Essential)
	assert(t, c.Binaries[0].Description == `abc description
test

a:
 * b
`)
	assert(t, c.Binaries[0].Depends.String() == "d")
	assert(t, c.Binaries[0].Recommends.String() == "rec")
	assert(t, c.Binaries[0].Suggests.String() == "s")
	assert(t, c.Binaries[0].Enhances.String() == "e")
	assert(t, c.Binaries[0].PreDepends.String() == "pd")
	assert(t, c.Binaries[0].Breaks.String() == "b")
	assert(t, c.Binaries[0].Conflicts.String() == "c")
	assert(t, c.Binaries[0].Replaces.String() == "rep")
	assert(t, c.Binaries[0].Provides.String() == "p")
	assert(t, c.Binaries[0].BuiltUsing.String() == "bu")

	assert(t, c.Binaries[1].Package == "abc")
	assert(t, len(c.Binaries[1].Architectures) == 0)
	assert(t, c.Binaries[1].Priority == "")
	assert(t, c.Binaries[1].Section == "")
	assert(t, !c.Binaries[1].Essential)
	assert(t, c.Binaries[1].Description == "")
	assert(t, c.Binaries[1].Depends.String() == "")
	assert(t, c.Binaries[1].Recommends.String() == "")
	assert(t, c.Binaries[1].Suggests.String() == "")
	assert(t, c.Binaries[1].Enhances.String() == "")
	assert(t, c.Binaries[1].PreDepends.String() == "")
	assert(t, c.Binaries[1].Breaks.String() == "")
	assert(t, c.Binaries[1].Conflicts.String() == "")
	assert(t, c.Binaries[1].Replaces.String() == "")
	assert(t, c.Binaries[1].Provides.String() == "")
	assert(t, c.Binaries[1].BuiltUsing.String() == "")

	assert(t, c.Binaries[2].Package == "abc-essential-no")
	assert(t, !c.Binaries[2].Essential)
}

// vim: foldmethod=marker
