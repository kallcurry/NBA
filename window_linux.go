package main

/*
#cgo LDFLAGS: -l:libgtk-3.so.0 -l:libgdk-3.so.0 -l:libwebkit2gtk-4.1.so.0 -l:libgobject-2.0.so.0
#include <stdlib.h>
extern int gtk_init_check(int*,char***);
extern void *gtk_window_new(int), *webkit_web_view_new(void);
extern void gtk_window_set_title(void*,const char*), gtk_window_set_default_size(void*,int,int),gtk_widget_set_size_request(void*,int,int);
extern void gtk_container_add(void*,void*),gtk_widget_show_all(void*),webkit_web_view_load_uri(void*,const char*);
extern void gtk_main(void),gtk_main_quit(void);
extern unsigned long g_signal_connect_data(void*,const char*,void (*)(void),void*,void*,int);
extern void gtk_window_set_decorated(void*,int),gtk_window_iconify(void*),gtk_window_maximize(void*),gtk_window_unmaximize(void*),gtk_window_close(void*);
extern int gtk_window_is_maximized(void*);
extern void gtk_window_begin_move_drag(void*,int,int,int,unsigned);
extern void gtk_window_begin_resize_drag(void*,int,int,int,int,unsigned);
extern int gtk_widget_get_allocated_width(void*),gtk_widget_get_allocated_height(void*);
extern int gdk_event_get_coords(void*,double*,double*),gdk_event_get_root_coords(void*,double*,double*),gdk_event_get_button(void*,unsigned*),gdk_event_get_event_type(void*);
extern unsigned gdk_event_get_time(void*);
extern void *webkit_web_view_get_user_content_manager(void*);
extern int webkit_user_content_manager_register_script_message_handler(void*,const char*);
extern void webkit_web_view_evaluate_javascript(void*,const char*,long,const char*,const char*,void*,void*,void*);
typedef struct {double red,green,blue,alpha;} Color;
extern void webkit_web_view_set_background_color(void*,const Color*);
static void toggle(void *win){
 if(gtk_window_is_maximized(win))gtk_window_unmaximize(win);
 else gtk_window_maximize(win);
}
static void minimize(void *manager,void *result,void *win){gtk_window_iconify(win);}
static void maximize(void *manager,void *result,void *win){toggle(win);}
static void closeWindow(void *manager,void *result,void *win){gtk_window_close(win);}
static int changed(void *win,void *event,void *view){
 const char *script=gtk_window_is_maximized(win)?"window.setZoom?.(true)":"window.setZoom?.(false)";
 webkit_web_view_evaluate_javascript(view,script,-1,NULL,NULL,NULL,NULL,NULL);
 return 0;
}
// Start the compositor drag directly from the original button event, including Wayland timestamps.
static int pressed(void *view,void *event,void *win){
 unsigned button=0;double x,y,rx,ry;
 if(!gdk_event_get_button(event,&button)||button!=1||!gdk_event_get_coords(event,&x,&y)||!gdk_event_get_root_coords(event,&rx,&ry))return 0;
 int w=gtk_widget_get_allocated_width(view),h=gtk_widget_get_allocated_height(view);
 unsigned stamp=gdk_event_get_time(event);
 int edge=y<6?(x<10?0:x>w-10?2:1):y>h-6?(x<10?5:x>w-10?7:6):x<6?3:x>w-6?4:-1;
 if(!gtk_window_is_maximized(win)&&edge>=0){
  gtk_window_begin_resize_drag(win,edge,button,rx,ry,stamp);
  return 1;
 }
 if(y<46&&x<w-170){
  if(gdk_event_get_event_type(event)==5)toggle(win);
  else gtk_window_begin_move_drag(win,button,rx,ry,stamp);
  return 1;
 }
 return 0;
}
static void frame(void *win,void *view){
 const Color dark={8./255,12./255,21./255,1};
 webkit_web_view_set_background_color(view,&dark);
 gtk_window_set_decorated(win,0);
 void *m=webkit_web_view_get_user_content_manager(view);
 #define connect(obj,name,func,data) g_signal_connect_data(obj,name,(void(*)(void))func,data,NULL,0)
 connect(m,"script-message-received::csMin",minimize,win);
 connect(m,"script-message-received::csMax",maximize,win);
 connect(m,"script-message-received::csClose",closeWindow,win);
 webkit_user_content_manager_register_script_message_handler(m,"csMin");
 webkit_user_content_manager_register_script_message_handler(m,"csMax");
 webkit_user_content_manager_register_script_message_handler(m,"csClose");
 connect(win,"window-state-event",changed,view);
 connect(view,"button-press-event",pressed,win);
}
static int run(char* url){
 if(!gtk_init_check(NULL,NULL))return 0;
 void *win=gtk_window_new(0), *view=webkit_web_view_new();
 gtk_window_set_title(win,"Courtside · 场边");
 frame(win,view);
 gtk_window_set_default_size(win,1320,836);
 gtk_widget_set_size_request(win,960,640);
 gtk_container_add(win,view);
 g_signal_connect_data(win,"destroy",gtk_main_quit,NULL,NULL,0);
 webkit_web_view_load_uri(view,url);
 gtk_widget_show_all(win);
 gtk_main();
 return 1;
}
*/
import "C"
import (
	"log"
	"unsafe"
)

func window(url string) {
	s := C.CString(url)
	defer C.free(unsafe.Pointer(s))
	if C.run(s) == 0 {
		log.Fatal("需要图形桌面环境")
	}
}
