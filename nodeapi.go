package nodeapi

/*
#define NAPI_VERSION 9
#include "node_api.h"
*/
import "C"

//export napi_register_module_v1
func napi_register_module_v1(env C.napi_env, exports C.napi_value) C.napi_value {
	return RegisterModuleV1(Env{sys: env}, Value{sys: exports}).sys
}

var RegisterModuleV1 func(env Env, exports Value) Value

func ModuleInit(f func(env Env, exports Value) Value) {
	RegisterModuleV1 = f
}

func Module(name string, f func(env Env, exports Value) Value) {
	RegisterModuleV1 = f
}

const VERSION = C.NAPI_VERSION

const EXPERIMENTAL = C.NAPI_EXPERIMENTAL
