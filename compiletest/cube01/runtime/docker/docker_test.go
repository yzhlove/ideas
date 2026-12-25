package docker

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/moby/moby/api/types/network"

	"github.com/yzhlove/ideas/compiletest/cube01/runtime"
)

func TestCreateOptions(t *testing.T) {
	opts := runtime.CreateOptions{
		TaskID: "T001", Image: "redis:6", Command: "redis-server", Args: []string{"--appendonly", "yes"},
		Env: []string{"TZ=UTC"}, CPULimit: 0.5, MemoryLimit: 128 << 20,
		Ports: []runtime.PortMapping{
			{HostPort: 16379, ContainerPort: 6379},
			{HostIP: "192.0.2.1", HostPort: 15353, ContainerPort: 53, Protocol: "udp"},
		},
		Mounts: []runtime.Mount{{Source: "/data", Target: "/mnt/data", ReadOnly: true}},
	}
	c, err := createOptions(opts)
	if err != nil {
		t.Fatal(err)
	}
	if c.Name != "cube-T001" || c.Image != "docker.io/library/redis:6" || c.Config.Labels[runtime.TaskIDLabel] != opts.TaskID {
		t.Fatal(c)
	}
	if c.Config.Entrypoint[0] != opts.Command || c.Config.Cmd[1] != "yes" || c.Config.Env[0] != opts.Env[0] {
		t.Fatal(c.Config)
	}
	h := c.HostConfig
	if h.AutoRemove || h.PublishAllPorts || h.Privileged || h.RestartPolicy.Name != "no" ||
		h.Memory != opts.MemoryLimit || h.NanoCPUs != 500_000_000 || !h.Mounts[0].ReadOnly {
		t.Fatal(h)
	}
	for port, want := range map[string]string{"6379/tcp": "127.0.0.1:16379", "53/udp": "192.0.2.1:15353"} {
		p := network.MustParsePort(port)
		binding := h.PortBindings[p][0]
		if _, ok := c.Config.ExposedPorts[p]; !ok || binding.HostIP.String()+":"+binding.HostPort != want {
			t.Fatal(port, binding)
		}
	}

	opts.Ports[0].HostPort = 0
	if _, err := createOptions(opts); !errors.Is(err, ErrInvalidPort) {
		t.Fatal(err)
	}
	opts.Ports = nil
	opts.Mounts[0].Source = "relative"
	if _, err := createOptions(opts); !errors.Is(err, ErrInvalidMount) {
		t.Fatal(err)
	}
}

// 使用临时 HTTP 服务测试 SDK 实际发出的请求，不依赖本机运行时。
func testRuntime(t *testing.T, handler http.HandlerFunc) *DockerRuntime {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	t.Setenv("DOCKER_HOST", "tcp://"+server.Listener.Addr().String())
	t.Setenv("DOCKER_API_VERSION", "1.41")
	t.Setenv("DOCKER_CERT_PATH", "")
	t.Setenv("DOCKER_TLS_VERIFY", "")
	d, err := New(Config{StopTimeout: 3 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	return d
}

func TestStopAlreadyExited(t *testing.T) {
	d := testRuntime(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1.41/containers/c/json":
			io.WriteString(w, `{"Id":"c","Config":{"Labels":{"cube.task.id":"T001"}},"State":{"Status":"running","Running":true}}`)
		case "/v1.41/containers/c/stop":
			if r.URL.Query().Get("t") != "3" {
				t.Error(r.URL)
			}
			w.WriteHeader(http.StatusNotModified)
		default:
			t.Error(r.URL)
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	if err := d.Stop(t.Context(), "c"); !errors.Is(err, runtime.ErrContainerAlreadyExited) {
		t.Fatalf("expected already exited, got %v", err)
	}
}

func TestPullStreamFailurePreventsCreate(t *testing.T) {
	d := testRuntime(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1.41/containers/json":
			io.WriteString(w, "[]")
		case "/v1.41/images/docker.io/library/redis:6/json":
			http.NotFound(w, r)
		case "/v1.41/images/create":
			io.WriteString(w, `{"status":"Downloading","id":"layer","progressDetail":{"current":2,"total":3}}
{"errorDetail":{"message":"registry failure"}}`)
		default:
			t.Errorf("unexpected request %s", r.URL)
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	err := d.Create(t.Context(), runtime.CreateOptions{TaskID: "T001", Image: "redis:6"})
	if !errors.Is(err, runtime.ErrImagePullFailed) || !strings.Contains(err.Error(), "registry failure") {
		t.Fatal(err)
	}
}
