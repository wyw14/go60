package main

import (
	"context"
	"fmt"
	"time"
	"example.com/go60/part"
	"example.com/go60/assembler"
)

func main() {
	v := part.UploadPart{ID:"demo", State:"new", UpdatedAt:time.Now()}
	err := assembler.Process(context.Background(), []part.UploadPart{v}, func(got part.UploadPart) error { fmt.Println(got.ID); return nil })
	if err != nil { panic(err) }
}
