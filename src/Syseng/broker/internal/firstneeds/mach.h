#include <stdint.h>
#include <stdlib.h>
typedef void *mach_lane;
mach_lane lane_open(const char *,const char *,int,int,int);
uint64_t lane_stamp(mach_lane);
int lane_live(mach_lane);
int lane_send(mach_lane,const void *,size_t);
int lane_read(mach_lane,void **);
void lane_close(mach_lane);
int lane_image(void *);
