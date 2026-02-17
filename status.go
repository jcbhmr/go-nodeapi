package nodeapi

/*
#define NAPI_VERSION 9
#include "node_api.h"
*/
import "C"
import "fmt"

type Status C.napi_status

const (
	Ok                            Status = C.napi_ok
	InvalidArg                    Status = C.napi_invalid_arg
	ObjectExpected                Status = C.napi_object_expected
	StringExpected                Status = C.napi_string_expected
	NameExpected                  Status = C.napi_name_expected
	FunctionExpected              Status = C.napi_function_expected
	NumberExpected                Status = C.napi_number_expected
	BooleanExpected               Status = C.napi_boolean_expected
	ArrayExpected                 Status = C.napi_array_expected
	GenericFailure                Status = C.napi_generic_failure
	PendingException              Status = C.napi_pending_exception
	Cancelled                     Status = C.napi_cancelled
	EscapeCalledTwice             Status = C.napi_escape_called_twice
	HandleScopeMismatch           Status = C.napi_handle_scope_mismatch
	CallbackScopeMismatch         Status = C.napi_callback_scope_mismatch
	QueueFull                     Status = C.napi_queue_full
	Closing                       Status = C.napi_closing
	BigIntExpected                Status = C.napi_bigint_expected
	DateExpected                  Status = C.napi_date_expected
	ArrayBufferExpected           Status = C.napi_arraybuffer_expected
	DetachableArrayBufferExpected Status = C.napi_detachable_arraybuffer_expected
	WouldDeadlock                 Status = C.napi_would_deadlock
	NoExternalBuffersAllowed      Status = C.napi_no_external_buffers_allowed
	CannotRunJS                   Status = C.napi_cannot_run_js
)

func (s Status) Error() string {
	switch s {
	case Ok:
		return "ok"
	case InvalidArg:
		return "invalid argument"
	case ObjectExpected:
		return "object expected"
	case StringExpected:
		return "string expected"
	case NameExpected:
		return "name expected"
	case FunctionExpected:
		return "function expected"
	case NumberExpected:
		return "number expected"
	case BooleanExpected:
		return "boolean expected"
	case ArrayExpected:
		return "array expected"
	case GenericFailure:
		return "generic failure"
	case PendingException:
		return "pending exception"
	case Cancelled:
		return "cancelled"
	case EscapeCalledTwice:
		return "escape called twice"
	case HandleScopeMismatch:
		return "handle scope mismatch"
	case CallbackScopeMismatch:
		return "callback scope mismatch"
	case QueueFull:
		return "queue full"
	case Closing:
		return "closing"
	case BigIntExpected:
		return "bigint expected"
	case DateExpected:
		return "Date expected"
	case ArrayBufferExpected:
		return "ArrayBuffer expected"
	case DetachableArrayBufferExpected:
		return "detachable ArrayBuffer expected"
	case WouldDeadlock:
		return "would deadlock"
	case NoExternalBuffersAllowed:
		return "no external buffers allowed"
	case CannotRunJS:
		return "cannot run JS"
	default:
		panic(fmt.Errorf("invalid %T value %#+v", s, s))
	}
}
