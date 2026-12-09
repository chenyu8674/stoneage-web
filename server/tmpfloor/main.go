package main
import (
  "fmt"
  "path/filepath"
  "sa/server/internal/data"
)
func main() {
  dir, _ := filepath.Abs("../../../gamedata")
  g, err := data.Load(dir)
  if err != nil { panic(err) }
  for _, id := range []int{1200,1300,1400,100,11107} {
    if f := g.Floors[id]; f != nil {
      fmt.Printf("%d %s\n", id, f.Name)
    } else {
      fmt.Printf("%d MISSING\n", id)
    }
  }
}
