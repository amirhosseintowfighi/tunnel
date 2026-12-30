package ops

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// The kernel carriers need modules that a small VPS kernel often lacks. The
// errors of ip(8) for that ("Unknown device type.") help nobody, so they are
// explained here, and setup can ask before it is too late.

// links lists the module and a harmless definition of each device type.
var links = map[string]struct {
	module string
	args   []string
}{
	"gre":    {"ip_gre", []string{"local", "192.0.2.1", "remote", "192.0.2.2", "key", "424242"}},
	"vxlan":  {"vxlan", []string{"id", "16000000", "local", "192.0.2.1", "remote", "192.0.2.2", "dstport", "65000"}},
	"sit":    {"sit", []string{"local", "192.0.2.1", "remote", "192.0.2.2"}},
	"ipip":   {"ipip", []string{"local", "192.0.2.1", "remote", "192.0.2.2"}},
	"xfrm":   {"xfrm_interface", []string{"if_id", "4242424"}},
	"ip6gre": {"ip6_gre", []string{"local", "2001:db8::1", "remote", "2001:db8::2"}},
}

// CanLink creates a device of the given type and removes it again; the error
// says what to do if this kernel cannot. It needs root.
func CanLink(kind string) error {
	l, ok := links[kind]
	if !ok {
		return fmt.Errorf("unknown device type %q", kind)
	}
	dev := "flcheck" + kind // several may be tried at once
	_, err := Run("ip", append([]string{"link", "add", dev, "type", kind}, l.args...)...)
	if err != nil && strings.Contains(err.Error(), "File exists") {
		return nil // another carrier or program is trying the same just now: the kernel can
	}
	if err != nil {
		return ExplainLink(kind, err)
	}
	_, _ = Run("ip", "link", "del", dev)
	return nil
}

// ExplainLink adds the reason and the remedy to an error from creating a device.
func ExplainLink(kind string, err error) error {
	if err == nil {
		return nil
	}
	s := err.Error()
	missing := false
	for _, w := range []string{"Unknown device type", "not supported", "No such device"} {
		missing = missing || strings.Contains(s, w)
	}
	switch {
	case missing:
		return MissingModule(links[kind].module)
	case strings.Contains(s, "Operation not permitted"):
		return errors.New("creating network devices is not allowed here: run as root, and not in a container without NET_ADMIN")
	case errors.Is(err, exec.ErrNotFound):
		return errors.New("the ip command is missing: install iproute2")
	}
	return err
}

// NoModule is the error for a kernel without a module.
type NoModule struct {
	Module  string
	Package string // the distribution's package that has it, if it is known
	CanLoad bool   // it may work after LoadModule
	how     string
}

func (e NoModule) Error() string {
	return fmt.Sprintf("this kernel has no %s module: %s", e.Module, e.how)
}

// MissingModule is the error for a kernel without module m.
func MissingModule(m string) error {
	e := NoModule{Module: m, how: "this distribution's kernel does not have it; use another carrier or another kernel"}
	switch {
	case Container():
		e.how = "this server is a container (LXC or OpenVZ), which cannot load kernel modules itself: ask the provider to load it on the host, or use another carrier"
	case inKernelDir(m):
		e.CanLoad = true
		e.how = "it is installed but cannot be loaded; look at: modprobe " + m + "; dmesg | tail"
	case debian():
		if osID() == "ubuntu" {
			e.Package, e.CanLoad = "linux-modules-extra-"+release(), true
		}
		e.how = "try: apt install linux-modules-extra-" + release() + "  (or linux-image-generic and a reboot, if the VPS has a cut-down cloud kernel)"
	}
	return e
}

// HasModule reports whether module m is loaded, built in, or can be loaded.
func HasModule(m string) bool {
	if _, err := os.Stat("/sys/module/" + m); err == nil {
		return true
	}
	return inKernelDir(m) || exec.Command("modprobe", "-n", "-q", m).Run() == nil
}

func release() string {
	b, _ := os.ReadFile("/proc/sys/kernel/osrelease")
	return strings.TrimSpace(string(b))
}

func inKernelDir(m string) bool {
	for _, f := range []string{"modules.builtin", "modules.dep"} {
		b, _ := os.ReadFile(filepath.Join("/lib/modules", release(), f))
		if strings.Contains(string(b), "/"+m+".ko") {
			return true
		}
	}
	return false
}

// Container reports whether this server is a container: its kernel and its clock
// belong to the host.
func Container() bool {
	if _, err := os.Stat("/proc/vz"); err == nil {
		if _, err := os.Stat("/proc/bc"); err != nil { // the host has both
			return true
		}
	}
	return exec.Command("systemd-detect-virt", "-q", "--container").Run() == nil
}

func debian() bool { _, err := os.Stat("/etc/debian_version"); return err == nil }

func osID() string {
	b, _ := os.ReadFile("/etc/os-release")
	for _, l := range strings.Split(string(b), "\n") {
		if v, ok := strings.CutPrefix(l, "ID="); ok {
			return strings.Trim(v, `"`)
		}
	}
	return ""
}
