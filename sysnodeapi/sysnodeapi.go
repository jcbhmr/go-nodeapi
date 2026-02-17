package main

/*
//go:cgo_export_static
//go:cgo_export_dynamic
//go:cgo_import_static
//go:cgo_import_dynamic
//go:cgo_ldflag
//go:cgo_dynamic_linker
*/

//go:cgo_import_dynamic libc_puts puts ""

//go:nosplit
func my_puts(s *byte) int {
	return 0
}

func main() {}

func init() {
	my_puts(&[]byte("Hello, World!\x00")[0])
}
