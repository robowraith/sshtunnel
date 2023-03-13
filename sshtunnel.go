package main

import (
  "github.com/kevinburke/ssh_config"
  "fmt"
  "os"
  "os/exec"
  "path/filepath"
  "strings"
  "bytes"
)
type Tunnel struct {
  Name       string
  Identifier string
  Server     string
  Active     bool
}

func get_tunnels(tunnels *[]Tunnel) bool {
  // decode ~/.ssh/config
  ssh_cfg_file, _ := os.Open(filepath.Join(os.Getenv("HOME"), ".ssh", "config"))
  ssh_cfg, _ := ssh_config.Decode(ssh_cfg_file)
  for _, host := range ssh_cfg.Hosts {
    for _, pattern := range host.Patterns {
      tunnelid := fmt.Sprint(pattern)
      if strings.Contains(tunnelid, "*") {
        continue
      }
      if strings.Contains(tunnelid, "tunnel") || strings.Contains(tunnelid, "ipmi"){
        tunnel := Tunnel{
          Name:       strings.Title(strings.Join(strings.Split(tunnelid, "_")[0:], " ")),
          Identifier: tunnelid,
          Active:     is_tunnel_active(tunnelid),
        }
        *tunnels = append(*tunnels, tunnel)
      }
    }
  }
  return true
}

func is_tunnel_active(tunnelid string) bool {
  var active bool
  socket := "/tmp/ssh_socket_" + tunnelid
  _, result := exec.Command("/usr/bin/ssh", "-S", socket, "-O", "check", tunnelid).Output()
  if result != nil {
    active = false
  } else {
    active = true
  }
  return active
}

func start_tunnel(tunnelid string) {
  err := exec.Command("/usr/bin/ssh", tunnelid).Start()
  if err != nil {
    fmt.Println("Error 2", err)
  }
  // TODO: Handle errors correctly
}

func stop_tunnel(tunnelid string) {
  socket := "/tmp/ssh_socket_" + tunnelid
  err := exec.Command("/usr/bin/ssh", "-S", socket, "-O", "exit", tunnelid).Start()
  if err != nil {
    fmt.Println("Error 3", err)
  }
  // TODO: Handle errors correctly
}

func display_tunnels(tunnels []Tunnel, active *[]int) string {
  active_tunnels := strings.Trim(strings.Join(strings.Fields(fmt.Sprint(*active)), ","), "[]")
  var tunnels_names []string
  var output bytes.Buffer
  for _, tunnel := range(tunnels) {
    tunnels_names = append(tunnels_names, tunnel.Name)
  }
  rofi_theme := "~/.config/rofi/jossh.rasi"
  cmd := exec.Command("/usr/bin/rofi", "-config", rofi_theme, "-i", "-dmenu", "-p", "SSH-Tunnel:", "-no-custom", "-a", active_tunnels)
  cmd.Stdin = strings.NewReader(strings.Join(tunnels_names, "\n"))
  cmd.Stdout = &output
  err := cmd.Run()
  if err != nil {
    if fmt.Sprint(err) == "exit status 1" {
      notifier_message := "Nothing selected"
      dunst_err := exec.Command("/usr/bin/dunstify", notifier_message, "-t", "1000").Start()
        if dunst_err != nil {
          fmt.Println("Error in Dunstify")
        }
    } else {
    fmt.Println(err)
    }
  }
  return output.String()
}

func main() {
  //create array of Tunnel-objects
  var tunnels []Tunnel
  // get all ssh tunnels from config
  get_tunnels(&tunnels)
  // extract active tunnels from tunnels and put index into active_tunnels
  var active_tunnels [] int
  for index, tunnel := range(tunnels) {
    if tunnel.Active {
      active_tunnels = append(active_tunnels, index)
    }
  }
  choice := display_tunnels(tunnels, &active_tunnels)
  for _, tunnel := range(tunnels) {
    if tunnel.Name == strings.TrimSpace(choice) {
      if tunnel.Active {
        notifier_message := "Stoping " + tunnel.Name
        err := exec.Command("/usr/bin/dunstify", notifier_message, "-u", "critical", "-t", "1000").Start()
        if err != nil {
          fmt.Println("Error in Dunstify")
        }
        stop_tunnel(tunnel.Identifier)
      } else {
        notifier_message := "Starting " + tunnel.Name
        err := exec.Command("/usr/bin/dunstify", notifier_message, "-t", "1000").Start()
        if err != nil {
          fmt.Println("Error in Dunstify")
        }
        start_tunnel(tunnel.Identifier)
      }
      break
    }
  }
}
