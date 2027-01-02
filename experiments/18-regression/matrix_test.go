// SPDX-License-Identifier: Apache-2.0

package regression

import (
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Keep release provenance independent of the full source revision.
// The first target is the public entry point used by a downstream module.
type consumer struct {
	repo, source, targets, client       string
	module, tag, release, asset, digest string
}

var consumers = []consumer{
	{
		repo: "rattler-arp", source: "e361ca91321cf959c46e15acbadce9c2321b52b6",
		targets: "//:arp",
		client:  "pub fn probe(x: u32) -> bool { arp::valid_ip(x) }",
		module:  "rattler_arp", tag: "v1.4.0", release: "e361ca91321cf959c46e15acbadce9c2321b52b6",
		asset: "rattler-arp-1.4.0.tar.gz", digest: "4efa9bb82b4797591c0ab952f38df98302495cd00998069d553ae040d11db0d9",
	},
	{
		repo: "rattler-ip", source: "e4432efdfe799a2938c18789167c57cde35edbb0",
		targets: "//:rattler_ip //datagram:rattler_datagram //forward:rattler_forward //fragments:rattler_fragments //packet:rattler_packet //radix:rattler_radix",
		client:  "pub fn probe(x: u32) -> bool { rattler_ip::cidr_contains(x, 0, 8) }",
		module:  "rattler_ip", tag: "v0.6.5", release: "e4432efdfe799a2938c18789167c57cde35edbb0",
		asset: "rattler_ip-0.6.5.tar.gz", digest: "95e4d678c6e27926494e03a623d90a91e8c10f31054d3e8ecf230a23c4e6872c",
	},
	{
		repo: "rattler-stp", source: "b8472dd37f224a334d40cd59d39e02beace81ec2",
		targets: "//:stp //change:change //codec:bpdu //convergence:convergence //election:election //fdb:fdb //gate:gate //migration:migration //rapid:rapid //recovery:recovery //rstbpdu:rstbpdu //rstime:rstime //timed:timed //timers:timers",
		client:  "pub fn probe(port: &stp::Port) -> u16 { port.id }",
		module:  "rattler_stp", tag: "v0.10.0", release: "d36007bd3e5a797e890fcc9c6672adee6c872787",
		asset: "rattler-stp-0.10.0.tar.gz", digest: "0eef0aa2e152a1c1309b57c280606ce646ac7160e17535ca3a39c7cd5233b0e7",
	},
	{
		repo: "rattle-acl-engine", source: "9576cb7ea1ffe3f1bb0ff7f697ac4f4aa600e678",
		targets: "//:rattle_net_acl",
		client:  "pub fn probe(x: u16) -> bool { rattle_net_acl::port_in_range(x, 1, 4095) }",
		module:  "rattle_net_acl", tag: "core-v0.0.4", release: "9576cb7ea1ffe3f1bb0ff7f697ac4f4aa600e678",
		asset: "rattle_net_acl-0.0.4.tar.gz", digest: "4d4875b800f8d975b270fb20889f3802eb85678efed7080eeed56b20c7bd16a7",
	},
	{
		repo: "rattler-switch", source: "a5383bb13274c3e40dfbdfea77b8f4fa2404b382",
		targets: "//bridge:bridge //control:control //ethernet:ethernet //fdb:fdb //lacp:lacp //lldp:lldp //policy:policy //ports:ports //rstp:rstp //topology:topology //vlan:vlan",
		client:  "pub fn probe() -> bridge::State { bridge::init() }",
		module:  "rattler_switch", tag: "v0.1.11", release: "fc489b89c1743c26d6d8993af1f19496a25aa110",
		asset: "rattler-switch-0.1.11.tar.gz", digest: "b7f070a7e209802fe784e06348271fb5aba2b7c01b538c810cedf734ba0530bd",
	},
	{
		repo: "rattle-rnd", source: "c7f364cad6d2a035d8598826878709864da002af",
		targets: "//:lz4 //ci:decode_cases //migration:compat",
		client:  "pub fn probe(data: &[u8]) -> Option<Vec<u8>> { lz4::decode(data) }",
		module:  "rattle_lz4_block", tag: "v0.1.7", release: "6f380435b3feea960158384f89211cbb3f9a83fe",
		asset: "rattle_lz4_block-0.1.7.tar.gz", digest: "2246b1e0b870167b863a892a487b50f0f0a716a86a28074810d7119d6f1a352f",
	},
}

// Use only retained network fixtures for the diagnostic candidate.
func networkFixtures(t *testing.T) []consumer {
	t.Helper()
	var selected []consumer
	for _, repo := range []string{"rattler-arp", "rattler-ip", "rattler-stp", "rattle-acl-engine", "rattler-switch"} {
		before := len(selected)
		for _, p := range consumers {
			if p.repo == repo {
				selected = append(selected, p)
			}
		}
		if len(selected) != before+1 {
			t.Fatalf("expected one network fixture for %s", repo)
		}
	}
	return selected
}

func TestNetworkFixtures(t *testing.T) {
	fixtures := networkFixtures(t)
	targets := 0
	for _, fixture := range fixtures {
		targets += len(strings.Fields(fixture.targets))
	}
	if len(fixtures) != 5 || targets != 33 {
		t.Fatalf("unexpected selection: %d libraries, %d targets", len(fixtures), targets)
	}
}

func TestConsumerPins(t *testing.T) {
	repos := map[string]bool{}
	total := 0
	for _, p := range consumers {
		if repos[p.repo] || p.client == "" || p.module == "" || p.asset == "" || p.tag == "" {
			t.Fatalf("invalid or duplicate consumer %q", p.repo)
		}
		repos[p.repo] = true
		for i, pin := range []string{p.source, p.release, p.digest} {
			size := 20
			if i == 2 {
				size = 32
			}
			if b, err := hex.DecodeString(pin); err != nil || len(b) != size {
				t.Errorf("%s: invalid pin %q", p.repo, pin)
			}
		}
		seen := map[string]bool{}
		for _, target := range strings.Fields(p.targets) {
			if seen[target] || !strings.HasPrefix(target, "//") || strings.Count(target, ":") != 1 {
				t.Errorf("%s: invalid or duplicate target %q", p.repo, target)
			}
			seen[target] = true
		}
		if len(seen) == 0 {
			t.Errorf("%s has no targets", p.repo)
		}
		total += len(seen)
	}
	if len(repos) != 6 || total != 36 {
		t.Fatalf("got %d repositories, %d targets", len(repos), total)
	}
}

// A successful command can still leave an empty or incomplete output set.
func requireOutput(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Size() == 0 {
		return fmt.Errorf("invalid artifact %s", path)
	}
	return nil
}

func TestConsumerOutputs(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "result")
	if requireOutput(dir) == nil || requireOutput(file) == nil {
		t.Fatal("accepted a directory or missing output")
	}
	for _, body := range []string{"", "artifact"} {
		if err := os.WriteFile(file, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
		if (requireOutput(file) == nil) != (body != "") {
			t.Fatalf("unexpected result for %q", body)
		}
	}
}
