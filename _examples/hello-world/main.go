package main

import (
	"time"

	"github.com/jcbhmr/go-nodeapi"
)

func main() {}

func init() {
	nodeapi.Module("hello-world", Init)
}

var Env nodeapi.Env

func Init(env nodeapi.Env, exports nodeapi.Value) nodeapi.Value {
	Env = env
	go func() {
		time.Sleep(1 * time.Second)
		fmt.Printf("Hello %s", Env.GetModuleFileName())
	}()
	return exports
}
