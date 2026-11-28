job "dice-roller" {
  datacenters = ["dc1"]
  type        = "service"

  group "api" {
    count = 2

    network {
      port "http" {
        to = 8080
      }
    }

    service {
      name = "dice-roller"
      port = "http"
      tags = ["dice-roller", "api", "rpg"]

      check {
        type     = "http"
        path     = "/health"
        interval = "10s"
        timeout  = "2s"
      }
    }

    task "dice-roller" {
      driver = "docker"

      config {
        image = "ghcr.io/joaomarcus12/devops---rolagem-de-dados:latest"
        ports = ["http"]
      }

      env {
        GIN_MODE = "release"
        PORT     = "8080"
      }

      resources {
        cpu    = 100
        memory = 128
      }

      restart {
        attempts = 3
        interval = "5m"
        delay    = "15s"
        mode     = "fail"
      }
    }
  }
}
