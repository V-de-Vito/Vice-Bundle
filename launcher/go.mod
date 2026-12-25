module bundlevice/launcher

go 1.26.0

require (
	github.com/jchv/go-webview2 v0.0.0
	golang.org/x/sys v0.0.0
)

require github.com/jchv/go-winloader v0.0.0 // indirect

replace (
	github.com/jchv/go-webview2 => ../godeps/jchv_go-webview2
	github.com/jchv/go-winloader => ../godeps/jchv_go-winloader
	golang.org/x/sys => ../godeps/golang_sys
)
