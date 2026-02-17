package nodeapi

/*
#define NAPI_VERSION 9
#include "node_api.h"
*/
import "C"
import "unsafe"

type ExtendedErrorInfo C.napi_extended_error_info

func (e *ExtendedErrorInfo) ErrorMessage() string {
	return C.GoString(e.error_message)
}

func (e *ExtendedErrorInfo) EngineReserved() unsafe.Pointer {
	return e.engine_reserved
}

func (e *ExtendedErrorInfo) EngineErrorCode() uint32 {
	return uint32(e.engine_error_code)
}

func (e *ExtendedErrorInfo) ErrorCode() Status {
	return Status(e.error_code)
}

func (e *ExtendedErrorInfo) Error() string {
	return e.ErrorMessage()
}
