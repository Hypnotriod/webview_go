//go:build !gtk3_webkit2gtk_4_1 && !gtk4_webkitgtk_6_0
// +build !gtk3_webkit2gtk_4_1 && !gtk4_webkitgtk_6_0

package webview

/*
#cgo linux openbsd freebsd netbsd pkg-config: gtk+-3.0 webkit2gtk-4.0
*/
import "C"
