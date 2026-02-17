package main

import (
	"errors"
	"io/fs"
	"path/filepath"
	"regexp"
)

// InlineIncludes takes an entry C/C++ header file and a map of resources and replaces all instances
// of '#include "resource/header.h"' in the entry file with a '//#region' block containing the contents
// of the header as provided by the resources map. This is then done iteratively until there are no more
// changes to be made. The resulting string is a single header file with all the includes inlined.
func InlineIncludes(entryName string, resources fs.FS) (string, error) {
	re := regexp.MustCompile(`#include\s+"([^"]+)"`)
	prevBytes, err := fs.ReadFile(resources, entryName)
	if err != nil {
		return "", err
	}
	prev := string(prevBytes)
	var curr string
	for {
		var replaceAllFuncErr error
		curr = re.ReplaceAllStringFunc(prev, func(match string) string {
			submatches := re.FindStringSubmatch(match)
			if len(submatches) != 2 {
				panic("unexpected regex match: " + match)
			}
			headerName := submatches[1]
			headerPath := filepath.Join(filepath.Dir(entryName), headerName)
			content, err := fs.ReadFile(resources, headerPath)
			if err != nil {
				if errors.Is(err, fs.ErrNotExist) {
					return match
				} else {
					replaceAllFuncErr = err
					return match + " /* ERROR */"
				}
			}
			return "//#region " + headerName + "\n" + string(content) + "\n//#endregion"
		})
		if replaceAllFuncErr != nil {
			return curr, replaceAllFuncErr
		}
		if curr == prev {
			break
		} else {
			prev = curr
		}
	}
	return curr, nil
}
