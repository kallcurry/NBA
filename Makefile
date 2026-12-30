export CGO_LDFLAGS_ALLOW := -l:lib(gtk-3|gdk-3|webkit2gtk-4\.1|gobject-2\.0)\.so\.0
.PHONY: test package
test:
	go vet ./...
	go test -race ./...

package:
	./package.sh
