package main

import (
  "github.com/kevinburke/ssh_config"
  "fmt"
  "os"
  "path/filepath"
  "strings"
)
type Tunnel struct {
  Name       string
  Identifier string
  Active     bool
}

func main() {
  f, _ := os.Open(filepath.Join(os.Getenv("HOME"), ".ssh", "config"))
  cfg, _ := ssh_config.Decode(f)
  for _, host := range cfg.Hosts {
    for _, pattern := range host.Patterns {
      tunnelid := fmt.Sprint(pattern)
      if strings.Contains(tunnelid, "*") {
        continue
      }
      if strings.Contains(tunnelid, "tunnel") || strings.Contains(tunnelid, "ipmi"){
        var tl int
        if strings.Contains(tunnelid, "tunnel") {
          tl = 7
        } else {
          tl = 5
        }
        tunnel := Tunnel{
          Name:       strings.ReplaceAll(tunnelid[tl:], "_", " "),
          Identifier: tunnelid,
        }
        fmt.Println(tunnel.Name, "->", tunnel.Identifier)
      }
    }
  }
}
/*
func is_tunnel_active(tunnel string) bool {

}

func start_tunnel(tunnel string) bool {

}

func stop_tunnel(tunnels string) bool {

}

func display_tunnels(tunnels []Tunnel, active []int) {

}

func main() {
  get_tunnels
}
*/
