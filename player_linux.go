//go:build linux && cgo && desktop

package main

/*
#cgo pkg-config: gtk+-3.0 webkit2gtk-4.1
#include <stdlib.h>
#include <gtk/gtk.h>
#include <webkit2/webkit2.h>
static gboolean fullscreen(GtkWidget *view,gpointer win){gtk_window_fullscreen(GTK_WINDOW(win));return TRUE;}
static gboolean restore(GtkWidget *view,gpointer win){gtk_window_unfullscreen(GTK_WINDOW(win));return TRUE;}
static void playClip(char *url,char *hint){
 gtk_init(NULL,NULL);
 const gchar *langs[]={"zh-CN","en-US",NULL};
 webkit_web_context_set_preferred_languages(webkit_web_context_get_default(),langs);
 GtkWidget *win=gtk_window_new(GTK_WINDOW_TOPLEVEL);
 gtk_window_set_title(GTK_WINDOW(win),"场边 · 精彩回放");
 gtk_window_set_default_size(GTK_WINDOW(win),960,540);
 gtk_window_set_position(GTK_WINDOW(win),GTK_WIN_POS_CENTER);
 GtkWidget *view=webkit_web_view_new();
 WebKitUserScript *script=webkit_user_script_new(hint,WEBKIT_USER_CONTENT_INJECT_TOP_FRAME,WEBKIT_USER_SCRIPT_INJECT_AT_DOCUMENT_START,NULL,NULL);
 webkit_user_content_manager_add_script(webkit_web_view_get_user_content_manager(WEBKIT_WEB_VIEW(view)),script);
 webkit_user_script_unref(script);
 GdkRGBA bg={0.03,0.05,0.09,1};
 webkit_web_view_set_background_color(WEBKIT_WEB_VIEW(view),&bg);
 gtk_container_add(GTK_CONTAINER(win),view);
 g_signal_connect(win,"destroy",G_CALLBACK(gtk_main_quit),NULL);
 g_signal_connect(view,"enter-fullscreen",G_CALLBACK(fullscreen),win);
 g_signal_connect(view,"leave-fullscreen",G_CALLBACK(restore),win);
 gtk_widget_show_all(win);
 webkit_web_view_load_uri(WEBKIT_WEB_VIEW(view),url);
 gtk_main();
}
*/
import "C"
import (
	"runtime"
	"unsafe"
)

func playClip(url string) {
	runtime.LockOSThread()
	v := C.CString(url)
	defer C.free(unsafe.Pointer(v))
	hint := C.CString(playerHint)
	defer C.free(unsafe.Pointer(hint))
	C.playClip(v, hint)
}
