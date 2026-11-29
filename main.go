package main

import (
	"fmt"

	"github.com/nothariharan/xr-go-pathfilter/secret"
	"github.com/nothariharan/xr-go-pathfilter/secrets"
)

func main() { fmt.Println(0  + fplain() + fcredentialsprovider() + ftokensource() + fcredential() + ftokencredential() + ftoken() + fserviceaccount() + fcredentials() + fpassword() + fprivatekey() + fapikey() + fenv() + fwordy() + secrets.Count() + secret.Count()) }
