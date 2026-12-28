module github.com/ceshihao/windowsupdate/examples/automatic_updates

go 1.24

replace github.com/ceshihao/windowsupdate => ../../

require (
	github.com/ceshihao/windowsupdate v0.0.2
	github.com/go-ole/go-ole v1.3.0
)

require golang.org/x/sys v0.1.0 // indirect
