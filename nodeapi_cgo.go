package nodeapi


import (
	"fmt"
	"runtime"
	"structs"
)

type Env struct {
	_   structs.HostLayout
	env C.napi_env
}

func (e Env) GetModuleFileName() (string, error) {
	result := new(*C.char)
	status := C.node_api_get_module_file_name(e.env, result)
	if status != C.napi_ok {
		return "", Status{status: status}
	}
	return C.GoString(*result), nil
}

type Value C.napi_value

type Status struct {
	_      structs.HostLayout
	status C.napi_status
}

func (s Status) Error() string {
	return fmt.Sprintf("napi_status error: %d", s.status)
}

func init() {
	runtime.LockOSThread()
}

var moduleInit func(env Env, exports Value) Value

func Module(name string, init func(env Env, exports Value) Value) {
	if moduleInit != nil {
		panic("nodeapi: module already defined")
	}
	moduleInit = init
}

//export napi_register_module_v1
func napi_register_module_v1(env C.napi_env, exports C.napi_value) C.napi_value {
	r := moduleInit(Env{env: env}, Value(exports))
	return (C.napi_value)(r)
}

//export node_api_module_get_api_version_v1
func node_api_module_get_api_version_v1() int32 {
	return C.NAPI_VERSION
}
