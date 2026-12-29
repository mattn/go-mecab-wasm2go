// wasi.c gives wasi-libc its system calls from host.go. build.sh links the
// functions with --wrap, in place of those that import WASI: when a module
// imports WASI, wasm2go adds a WASI runtime, with files, sockets and
// processes, of which MeCab needs only to read files.
//
// It also gives MeCab its dictionaries, which host.go maps from the file
// where it can. The memory for them is aligned to a page of any system.
#include <stdlib.h>
#include <wasi/api.h>

#define HOST_PAGE 65536

__attribute__((import_module("env"), import_name("map_file"))) __wasi_errno_t host_map_file(int fd, void *p, size_t length);
__attribute__((import_module("env"), import_name("unmap_file"))) void host_unmap_file(void *p, size_t length);

void *map_file(int fd, size_t length)
{
  void *p = NULL;
  if (length <= SIZE_MAX - HOST_PAGE)
    p = aligned_alloc(HOST_PAGE, (length + HOST_PAGE - 1) & -HOST_PAGE);
  if (p != NULL && host_map_file(fd, p, length) != 0) {
    free(p);
    p = NULL;
  }
  return p;
}

void unmap_file(void *p, size_t length)
{
  host_unmap_file(p, length);
  free(p);
}

// The host function "name" of host.go, and the system call that calls it.
#define HOST(result, name, params, args) \
  __attribute__((import_module("env"), import_name(#name))) result host_##name params; \
  result __wrap___wasi_##name params { return host_##name args; }

HOST(__wasi_errno_t, environ_get, (uint8_t **environ, uint8_t *buf),
     (environ, buf))
HOST(__wasi_errno_t, environ_sizes_get, (__wasi_size_t *count, __wasi_size_t *size),
     (count, size))
HOST(__wasi_errno_t, clock_time_get, (__wasi_clockid_t id, __wasi_timestamp_t precision, __wasi_timestamp_t *time),
     (id, precision, time))
HOST(__wasi_errno_t, fd_close, (__wasi_fd_t fd),
     (fd))
HOST(__wasi_errno_t, fd_fdstat_get, (__wasi_fd_t fd, __wasi_fdstat_t *stat),
     (fd, stat))
HOST(__wasi_errno_t, fd_fdstat_set_flags, (__wasi_fd_t fd, __wasi_fdflags_t flags),
     (fd, flags))
HOST(__wasi_errno_t, fd_filestat_get, (__wasi_fd_t fd, __wasi_filestat_t *stat),
     (fd, stat))
HOST(__wasi_errno_t, fd_prestat_get, (__wasi_fd_t fd, __wasi_prestat_t *stat),
     (fd, stat))
HOST(__wasi_errno_t, fd_prestat_dir_name, (__wasi_fd_t fd, uint8_t *path, __wasi_size_t len),
     (fd, path, len))
HOST(__wasi_errno_t, fd_read, (__wasi_fd_t fd, const __wasi_iovec_t *iovs, size_t len, __wasi_size_t *nread),
     (fd, iovs, len, nread))
HOST(__wasi_errno_t, fd_seek, (__wasi_fd_t fd, __wasi_filedelta_t offset, __wasi_whence_t whence, __wasi_filesize_t *pos),
     (fd, offset, whence, pos))
HOST(__wasi_errno_t, fd_write, (__wasi_fd_t fd, const __wasi_ciovec_t *iovs, size_t len, __wasi_size_t *nwritten),
     (fd, iovs, len, nwritten))
HOST(__wasi_errno_t, path_open, (__wasi_fd_t fd, __wasi_lookupflags_t dirflags, const char *path, __wasi_oflags_t oflags, __wasi_rights_t rights, __wasi_rights_t inheriting, __wasi_fdflags_t fdflags, __wasi_fd_t *opened),
     (fd, dirflags, path, oflags, rights, inheriting, fdflags, opened))

__attribute__((import_module("env"), import_name("proc_exit"))) _Noreturn void host_proc_exit(__wasi_exitcode_t code);
_Noreturn void __wrap___wasi_proc_exit(__wasi_exitcode_t code) { host_proc_exit(code); }
