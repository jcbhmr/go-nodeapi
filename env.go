package nodeapi

/*
#define NAPI_VERSION 9
#include "node_api.h"
*/
import "C"
import "structs"

type Env struct {
	_     structs.HostLayout
	sys C.napi_env
}

func EnvFromC(sys C.napi_env) Env {
	return Env{sys: sys}
}

func (e Env) Sys() any {
	return e.sys
}

func (e Env) GetLastErrorInfo() (*ExtendedErrorInfo, error) {
	var info *C.napi_extended_error_info
	status := C.napi_get_last_error_info(e.sys, &info)
	if status != C.napi_ok {
		return nil, Status(status)
	}
	infoCopy := new(C.napi_extended_error_info)
	*infoCopy = *info
	return (*ExtendedErrorInfo)(infoCopy), nil
}

func (e Env) Throw(error_ Value) error {
	status := C.napi_throw(e.sys, error_.sys)
	if status != C.napi_ok {
		return Status(status)
	}
	return nil
}
