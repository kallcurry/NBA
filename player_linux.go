//go:build linux && cgo && desktop

package main

/*
#cgo pkg-config: gtk+-3.0 webkit2gtk-4.1
#include <stdlib.h>
#include <math.h>
#cgo LDFLAGS: -lm
#include <gtk/gtk.h>
#include <webkit2/webkit2.h>
// Apply the shape to both the top-level surface and its input region.
static void shape(GtkWidget *widget,GtkAllocation *a,gpointer data){
 GdkWindow *w=gtk_widget_get_window(widget);
 if(!w)return;
 if(gdk_window_get_state(w)&(GDK_WINDOW_STATE_FULLSCREEN|GDK_WINDOW_STATE_MAXIMIZED)){
  gdk_window_shape_combine_region(w,NULL,0,0);
  gdk_window_input_shape_combine_region(w,NULL,0,0);
  return;
 }
 int r=MIN(20,MIN(a->width,a->height)/2);
 cairo_rectangle_int_t body={0,r,a->width,a->height-2*r};
 cairo_region_t *mask=cairo_region_create_rectangle(&body);
 for(int y=0;y<r;y++){
  double d=r-y-.5;
  int x=(int)(r-sqrt(r*r-d*d)+.5);
  cairo_rectangle_int_t row={x,y,a->width-2*x,1};
  cairo_region_union_rectangle(mask,&row);
  row.y=a->height-1-y;
  cairo_region_union_rectangle(mask,&row);
 }
 gdk_window_shape_combine_region(w,mask,0,0);
 gdk_window_input_shape_combine_region(w,mask,0,0);
 cairo_region_destroy(mask);
}
static gboolean shapeMain(gpointer data){
 GList *all=gtk_window_list_toplevels();
 for(GList *p=all;p;p=p->next){
  GtkWidget *widget=GTK_WIDGET(p->data);
  if(!gtk_widget_get_realized(widget)||!g_str_has_prefix(gtk_window_get_title(GTK_WINDOW(widget))?:"", "Courtside"))continue;
  g_signal_connect(widget,"size-allocate",G_CALLBACK(shape),NULL);
  GtkAllocation a;
  gtk_widget_get_allocation(widget,&a);
  shape(widget,&a,NULL);
 }
 g_list_free(all);
 return G_SOURCE_REMOVE;
}
static void roundMain(){g_idle_add(shapeMain,NULL);}
static gboolean fullscreen(GtkWidget *view,gpointer win){gtk_window_fullscreen(GTK_WINDOW(win));return TRUE;}
static gboolean restore(GtkWidget *view,gpointer win){gtk_window_unfullscreen(GTK_WINDOW(win));return TRUE;}
static int catalog;
static void control(WebKitUserContentManager *manager,WebKitJavascriptResult *result,gpointer data){
 GtkWindow *w=GTK_WINDOW(data);
 gchar *cmd=jsc_value_to_string(webkit_javascript_result_get_js_value(result));
 if(catalog && g_str_has_prefix(cmd,"catalog:")){
  if(strlen(cmd)<262144){fputs(cmd,stdout);fflush(stdout);}
  gtk_main_quit();
 }else if(!g_strcmp0(cmd,"close")) gtk_window_close(w);
 else if(!g_strcmp0(cmd,"min")) gtk_window_iconify(w);
 else if(!g_strcmp0(cmd,"max")){
  if(gtk_window_is_maximized(w))gtk_window_unmaximize(w);else gtk_window_maximize(w);
 }else if(!g_strcmp0(cmd,"move")){
  GdkSeat *seat=gdk_display_get_default_seat(gtk_widget_get_display(GTK_WIDGET(w)));
  int x,y;
  gdk_device_get_position(gdk_seat_get_pointer(seat),NULL,&x,&y);
  gtk_window_begin_move_drag(w,1,x,y,GDK_CURRENT_TIME);
 }
 g_free(cmd);
}
static void playClip(char *url,char *hint,int scan){
 catalog=scan;
 gtk_init(NULL,NULL);
 const gchar *langs[]={"zh-CN","en-US",NULL};
 webkit_web_context_set_preferred_languages(webkit_web_context_get_default(),langs);
 GtkWidget *win=gtk_window_new(GTK_WINDOW_TOPLEVEL);
 gtk_window_set_title(GTK_WINDOW(win),"场边 · 精彩回放");
 gtk_window_set_default_size(GTK_WINDOW(win),960,540);
 gtk_window_set_position(GTK_WINDOW(win),GTK_WIN_POS_CENTER);
 gtk_window_set_decorated(GTK_WINDOW(win),FALSE);
 GtkWidget *view=webkit_web_view_new();
 if(!catalog)webkit_settings_set_media_playback_requires_user_gesture(webkit_web_view_get_settings(WEBKIT_WEB_VIEW(view)),FALSE);
 if(!catalog && g_strcmp0(g_getenv("COURTSIDE_PLAYBACK_TEST"),"1")==0)
 webkit_settings_set_enable_write_console_messages_to_stdout(webkit_web_view_get_settings(WEBKIT_WEB_VIEW(view)),TRUE);
 WebKitUserContentManager *mgr=webkit_web_view_get_user_content_manager(WEBKIT_WEB_VIEW(view));
 g_signal_connect(mgr,"script-message-received::courtside",G_CALLBACK(control),win);
 webkit_user_content_manager_register_script_message_handler(mgr,"courtside");
 WebKitUserScript *script=webkit_user_script_new(hint,WEBKIT_USER_CONTENT_INJECT_TOP_FRAME,WEBKIT_USER_SCRIPT_INJECT_AT_DOCUMENT_START,NULL,NULL);
 webkit_user_content_manager_add_script(webkit_web_view_get_user_content_manager(WEBKIT_WEB_VIEW(view)),script);
 webkit_user_script_unref(script);
 GdkRGBA bg={0.03,0.05,0.09,1};
 webkit_web_view_set_background_color(WEBKIT_WEB_VIEW(view),&bg);
 GtkCssProvider *theme=gtk_css_provider_new();
 gtk_css_provider_load_from_data(theme,"window,webview {background:#080d17;}",-1,NULL);
 gtk_style_context_add_provider_for_screen(gdk_screen_get_default(),GTK_STYLE_PROVIDER(theme),GTK_STYLE_PROVIDER_PRIORITY_APPLICATION);
 g_object_unref(theme);
 gtk_container_add(GTK_CONTAINER(win),view);
 g_signal_connect(win,"destroy",G_CALLBACK(gtk_main_quit),NULL);
 g_signal_connect(view,"enter-fullscreen",G_CALLBACK(fullscreen),win);
 g_signal_connect(view,"leave-fullscreen",G_CALLBACK(restore),win);
 g_signal_connect(win,"size-allocate",G_CALLBACK(shape),NULL);
 if(catalog)gtk_widget_realize(win);else gtk_widget_show_all(win);
 GtkAllocation alloc;
 gtk_widget_get_allocation(win,&alloc);
 shape(win,&alloc,NULL);
 webkit_web_view_load_uri(WEBKIT_WEB_VIEW(view),url);
 gtk_main();
}
*/
import "C"
import (
	"runtime"
	"unsafe"
)

func roundMainWindow() { C.roundMain() }

func playClip(url string) {
	runtime.LockOSThread()
	v := C.CString(url)
	defer C.free(unsafe.Pointer(v))
	hint := C.CString(playerScript())
	defer C.free(unsafe.Pointer(hint))
	scan := C.int(0)
	if indexing {
		scan = 1
	}
	C.playClip(v, hint, scan)
}
