package main

import (
  "github.com/kevinburke/ssh_config"
  "fmt"
  "os"
  "exec"
  "path/filepath"
  "strings"
)
type Tunnel struct {
  Name       string
  Identifier string
  Server     string
  Active     bool
}

func get_tunnels(*ssh_cfg) []tunnels {
  for _, host := range ssh_cfg.Hosts {
    for _, pattern := range host.Patterns {
      tunnelid := fmt.Sprint(pattern)
      server := host.Hostname
      if strings.Contains(tunnelid, "*") {
        continue
      }
      if strings.Contains(tunnelid, "tunnel") || strings.Contains(tunnelid, "ipmi"){
        tunnel := Tunnel{
          Name:       strings.Join(strings.Split(tunnelid, "_")[0:], " "),
          Identifier: tunnelid,
          Active: is_tunnel_active(tunnelid)
        }
      }
    }
  }
}

func is_tunnel_active(tunnelid string) bool {
  socket := "/tmp/ssh_sockets_" + tunnelid
  _, err := exec("ssh", "-S", socket, "-O", "check")
  var active bool
  if err != nil {
    active = false
  } else {
    active = true
  }
  return active
}

func start_tunnel(tunnelid string, server string) {
  _, _ := exec("ssh", "tunnelid")
  }
}

func stop_tunnel(tunnelid string) {
  socket := "/tmp/ssh_sockets_" + tunnelid
  _, _ := exec("ssh", "-S", socket, "-O", "exit")
}
/*
func display_tunnels(tunnels []Tunnel, active []int) {

}

*/
func main() {
  if err := os.Mkdir("/tmp/ssh_sockets", os.ModePerm); err != nil {
        log.Fatal(err)
    }

  ssh_cfg_file, _ := os.Open(filepath.Join(os.Getenv("HOME"), ".ssh", "config"))
  ssh_cfg, _ := ssh_config.Decode(ssh_cfg_file)

  get_tunnels(*ssh_cfg)
}
