module bundlevice/ressources

go 1.27.5

require github.com/tc-hib/winres v0.0.0

require (
	github.com/nfnt/resize v0.0.0 // indirect
	golang.org/x/image v0.12.0 // indirect
)

replace (
	github.com/nfnt/resize => ../../godeps/nfnt_resize
	github.com/tc-hib/winres => ../../godeps/tc-hib_winres
	golang.org/x/image => ../../godeps/golang_image
)
