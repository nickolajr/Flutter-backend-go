package extension

import (
	"path"
	"strings"

	"github.com/Shopify/go-lua"
)

type Metadata struct {
	Name string
}

func GetMetadata(fpath string) Metadata {
	L := lua.NewState()
	lua.OpenLibraries(L)
	err := lua.DoFile(L, fpath)
	if err != nil {
		println(err)
	}

	name := strings.ToUpper(strings.Split(path.Base(fpath), ".")[0])

	println(name)

	L.Global(name)
	if !L.IsTable(1) {
		println(("Table not found: %s"), name)
		L.Pop(1)
	}

	L.Field(-1, "GetMetadata")

	L.PushValue(-2)
	L.Remove(-3)

	errInt := 0

	err = L.ProtectedCall(1, 1, errInt)

	if err != nil {
		println(err)
	}

	res := L.ToValue(-1)
	if resString, ok := res.(map[string]string); ok {
		println(resString)
	} else {
		println("Not of type map[string]interface")
	}

	println(name)

	// lua.NewState().ProtectedCall(0, 1, err)
	if errInt != 0 {
		// printf("Error")
	}

	var data Metadata
	data.Name = name  
	return data
}