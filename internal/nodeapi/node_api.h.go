package nodeapi

//go:generate go run github.com/jcbhmr/go-nodeapi/v9/internal/cmd/generate-node-api-headers

/*
#define NAPI_VERSION 9
#include "node_api.h"
*/
import "C"

var Napi_set_instance_data = C.napi_set_instance_data
var Napi_get_instance_data = C.napi_get_instance_data

type Napi_status = C.napi_status

const (
	Napi_ok                              Napi_status = C.napi_ok
	Napi_invalid_arg                                 = C.napi_invalid_arg
	Napi_object_expected                             = C.napi_object_expected
	Napi_string_expected                             = C.napi_string_expected
	Napi_name_expected                               = C.napi_name_expected
	Napi_function_expected                           = C.napi_function_expected
	Napi_number_expected                             = C.napi_number_expected
	Napi_boolean_expected                            = C.napi_boolean_expected
	Napi_array_expected                              = C.napi_array_expected
	Napi_generic_failure                             = C.napi_generic_failure
	Napi_pending_exception                           = C.napi_pending_exception
	Napi_cancelled                                   = C.napi_cancelled
	Napi_escape_called_twice                         = C.napi_escape_called_twice
	Napi_handle_scope_mismatch                       = C.napi_handle_scope_mismatch
	Napi_callback_scope_mismatch                     = C.napi_callback_scope_mismatch
	Napi_queue_full                                  = C.napi_queue_full
	Napi_closing                                     = C.napi_closing
	Napi_bigint_expected                             = C.napi_bigint_expected
	Napi_date_expected                               = C.napi_date_expected
	Napi_arraybuffer_expected                        = C.napi_arraybuffer_expected
	Napi_detachable_arraybuffer_expected             = C.napi_detachable_arraybuffer_expected
	Napi_would_deadlock                              = C.napi_would_deadlock
	Napi_no_external_buffers_allowed                 = C.napi_no_external_buffers_allowed
	Napi_cannot_run_js                               = C.napi_cannot_run_js
)

type Napi_extended_error_info = C.napi_extended_error_info
type Napi_env = C.napi_env
type Node_api_basic_env = C.node_api_basic_env
type Napi_value = C.napi_value
type Napi_threadsafe_function = C.napi_threadsafe_function
type Napi_threadsafe_function_release_mode = C.napi_threadsafe_function_release_mode

const (
	Napi_tsfn_release Napi_threadsafe_function_release_mode = C.napi_tsfn_release
	Napi_tsfn_abort                                         = C.napi_tsfn_abort
)

type Napi_threadsafe_function_call_mode = C.napi_threadsafe_function_call_mode

const (
	Napi_tsfn_nonblocking Napi_threadsafe_function_call_mode = C.napi_tsfn_nonblocking
	Napi_tsfn_blocking                                       = C.napi_tsfn_blocking
)

type Napi_handle_scope = C.napi_handle_scope
type Napi_escapable_handle_scope = C.napi_escapable_handle_scope
type Napi_ref = C.napi_ref
type Napi_type_tag = C.napi_type_tag
type Napi_async_cleanup_hook_handle = C.napi_async_cleanup_hook_handle
type Napi_callback_info = C.napi_callback_info
type Napi_callback = C.napi_callback
type Node_api_basic_finalize = C.node_api_basic_finalize
type Napi_finalize = C.napi_finalize
type Napi_async_execute_callback = C.napi_async_execute_callback
type Napi_async_complete_callback = C.napi_async_complete_callback
type Napi_threadsafe_function_call_js = C.napi_threadsafe_function_call_js
type Napi_cleanup_hook = C.napi_cleanup_hook
type Napi_async_cleanup_hook = C.napi_async_cleanup_hook

var Napi_get_last_error_info = C.napi_get_last_error_info
var Napi_throw = C.napi_throw
var Napi_throw_error = C.napi_throw_error
var Napi_throw_type_error = C.napi_throw_type_error
var Napi_throw_range_error = C.napi_throw_range_error
var Napi_throw_syntax_error = C.napi_throw_syntax_error
var Napi_is_error = C.napi_is_error
var Napi_create_error = C.napi_create_error
var Napi_create_type_error = C.napi_create_type_error
var Napi_create_range_error = C.napi_create_range_error
