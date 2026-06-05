package nodes

import "testing"

func TestK3sNodeStatusForNodePrefersReadyControlPlane(t *testing.T) {
	got, ok := K3sNodeStatusForNode(K3sNodeMatchInput{Role: "control-plane"}, map[string]K3sNodeStatus{
		"server-a": {Name: "server-a", Ready: false, OS: "linux", Role: "control-plane"},
		"server-b": {Name: "server-b", Ready: true, OS: "linux", Role: "control-plane"},
	})
	if !ok {
		t.Fatal("expected control-plane node to be found")
	}
	if got.Name != "server-b" {
		t.Fatalf("expected ready control-plane server-b, got %+v", got)
	}
}

func TestK3sNodeStatusForNodeMatchesWorkerIdentityOrder(t *testing.T) {
	nodes := map[string]K3sNodeStatus{
		"host-a":   {Name: "host-a", Ready: true, OS: "linux"},
		"node-row": {Name: "node-row", Ready: true, OS: "linux"},
		"k3s-a":    {Name: "k3s-a", Ready: false, OS: "linux"},
	}
	got, ok := K3sNodeStatusForNode(K3sNodeMatchInput{
		Role:        "worker",
		K3sNodeName: " k3s-a ",
		Hostname:    "host-a",
		Name:        "node-row",
		OS:          "Ubuntu 22.04",
	}, nodes)
	if !ok {
		t.Fatal("expected worker node to be found")
	}
	if got.Name != "k3s-a" {
		t.Fatalf("expected k3s_node_name to win, got %+v", got)
	}
}

func TestK3sNodeStatusForNodeSkipsIncompatibleOS(t *testing.T) {
	nodes := map[string]K3sNodeStatus{
		"k3s-a":  {Name: "k3s-a", Ready: true, OS: "linux"},
		"host-a": {Name: "host-a", Ready: true, OS: "windows"},
	}
	got, ok := K3sNodeStatusForNode(K3sNodeMatchInput{
		Role:        "worker",
		K3sNodeName: "k3s-a",
		Hostname:    "host-a",
		OS:          "windows Microsoft Windows",
	}, nodes)
	if !ok {
		t.Fatal("expected compatible fallback node to be found")
	}
	if got.Name != "host-a" {
		t.Fatalf("expected windows-compatible host-a, got %+v", got)
	}
}

func TestK3sNodeCompatibleWithNode(t *testing.T) {
	tests := []struct {
		name string
		node K3sNodeMatchInput
		live K3sNodeStatus
		want bool
	}{
		{name: "empty live OS is compatible", node: K3sNodeMatchInput{OS: "windows"}, live: K3sNodeStatus{}, want: true},
		{name: "control plane bypasses OS check", node: K3sNodeMatchInput{Role: "control-plane", OS: "windows"}, live: K3sNodeStatus{OS: "linux"}, want: true},
		{name: "windows requires windows", node: K3sNodeMatchInput{OS: "windows Microsoft Windows"}, live: K3sNodeStatus{OS: "windows"}, want: true},
		{name: "windows rejects linux", node: K3sNodeMatchInput{OS: "windows"}, live: K3sNodeStatus{OS: "linux"}, want: false},
		{name: "ubuntu accepts linux", node: K3sNodeMatchInput{OS: "Ubuntu 22.04"}, live: K3sNodeStatus{OS: "linux"}, want: true},
		{name: "unknown row OS is compatible", node: K3sNodeMatchInput{OS: "freebsd"}, live: K3sNodeStatus{OS: "linux"}, want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := K3sNodeCompatibleWithNode(tt.node, tt.live); got != tt.want {
				t.Fatalf("compatible=%v, want %v", got, tt.want)
			}
		})
	}
}

func TestK3sNodeRole(t *testing.T) {
	if got := K3sNodeRole(map[string]string{"node-role.kubernetes.io/control-plane": ""}); got != "control-plane" {
		t.Fatalf("control-plane role=%q", got)
	}
	if got := K3sNodeRole(map[string]string{"node-role.kubernetes.io/master": ""}); got != "control-plane" {
		t.Fatalf("master role=%q", got)
	}
	if got := K3sNodeRole(map[string]string{"kubernetes.io/os": "linux"}); got != "worker" {
		t.Fatalf("worker role=%q", got)
	}
}

func TestParseKubectlNodeJSON(t *testing.T) {
	raw := []byte(`{
		"items": [
			{
				"metadata": {
					"name": " worker-1 ",
					"labels": {
						"kubernetes.io/os": " Linux "
					}
				},
				"status": {
					"conditions": [
						{"type": "Ready", "status": "True"}
					]
				}
			},
			{
				"metadata": {
					"name": "server-1",
					"labels": {
						"beta.kubernetes.io/os": "linux",
						"node-role.kubernetes.io/master": ""
					}
				},
				"status": {
					"conditions": [
						{"type": "Ready", "status": "False"}
					]
				}
			},
			{
				"metadata": {
					"name": " ",
					"labels": {"kubernetes.io/os": "linux"}
				},
				"status": {
					"conditions": [{"type": "Ready", "status": "True"}]
				}
			}
		]
	}`)

	got := ParseKubectlNodeJSON(raw)
	if len(got) != 2 {
		t.Fatalf("expected two nodes, got %+v", got)
	}
	worker := got["worker-1"]
	if worker.Name != "worker-1" || !worker.Ready || worker.OS != "linux" || worker.Role != "worker" {
		t.Fatalf("unexpected worker: %+v", worker)
	}
	server := got["server-1"]
	if server.Name != "server-1" || server.Ready || server.OS != "linux" || server.Role != "control-plane" {
		t.Fatalf("unexpected server: %+v", server)
	}
}

func TestParseKubectlNodeJSONRejectsInvalidOrEmptyPayload(t *testing.T) {
	if got := ParseKubectlNodeJSON([]byte(`not-json`)); got != nil {
		t.Fatalf("expected invalid JSON to return nil, got %+v", got)
	}
	if got := ParseKubectlNodeJSON([]byte(`{"items":[]}`)); got != nil {
		t.Fatalf("expected empty items to return nil, got %+v", got)
	}
}
