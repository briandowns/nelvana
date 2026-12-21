/*-
 * SPDX-License-Identifier: BSD-2-Clause
 *
 * Copyright (c) 2026 Brian J. Downs
 *
 * Redistribution and use in source and binary forms, with or without
 * modification, are permitted provided that the following conditions
 * are met:
 * 1. Redistributions of source code must retain the above copyright
 *    notice, this list of conditions and the following disclaimer.
 * 2. Redistributions in binary form must reproduce the above copyright
 *    notice, this list of conditions and the following disclaimer in the
 *    documentation and/or other materials provided with the distribution.
 *
 * THIS SOFTWARE IS PROVIDED BY THE REGENTS AND CONTRIBUTORS ``AS IS'' AND
 * ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT LIMITED TO, THE
 * IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR A PARTICULAR PURPOSE
 * ARE DISCLAIMED.  IN NO EVENT SHALL THE REGENTS OR CONTRIBUTORS BE LIABLE
 * FOR ANY DIRECT, INDIRECT, INCIDENTAL, SPECIAL, EXEMPLARY, OR CONSEQUENTIAL
 * DAMAGES (INCLUDING, BUT NOT LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS
 * OR SERVICES; LOSS OF USE, DATA, OR PROFITS; OR BUSINESS INTERRUPTION)
 * HOWEVER CAUSED AND ON ANY THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT
 * LIABILITY, OR TORT (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY
 * OUT OF THE USE OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF
 * SUCH DAMAGE.
 */

#include <errno.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <unistd.h>
#include <uuid/uuid.h>

#include "db.h"

uint8_t
build_exec_command(container_t *container, char *cmd[11][128])
{
    if (container == NULL || cmd == NULL) {
        return 1;
    }

    uuid_t binuuid;
    char uuid_str[37];
    uuid_generate_random(binuuid);
    uuid_unparse_lower(binuuid, uuid_str);
 
    *cmd[0] = "/usr/local/bin/sudo";
    *cmd[1] = "/usr/local/bin/podman";
    *cmd[2] = "run";
    *cmd[3] = "--rm";
    *cmd[4] = "--interactive";
    *cmd[5] = "--tty";
    *cmd[6] = "--name";
    *cmd[7] = uuid_str;

    if (container->is) {
        args[8] = "--os=linux";
    }

    args[9] = container->image_name;
    args[10] = container->exec_path;
    args[11] = NULL;

    *cmd = args;
    return 0;
}

int
main(int argc, char **argv)
{
    if (argc != 2) {
        fprintf(stderr, "error: user id required\n");
        return 1;
    }

    char *end = NULL;
    errno = 0;
    unsigned long long id = strtoull(argv[1], &end, 10);
    if (errno != 0 || end == argv[1] || *end != '\0') {
        fprintf(stderr, "error: invalid user id\n");
        return 1;
    }

    if (db_init(DB_PATH) != 0) {
        fprintf(stderr, "error: database unavailable\n");
        return 1;
    }

    container_t *container = db_container_get_by_user_id((uint64_t)id);
    db_close();
    if (container == NULL) {
        fprintf(stderr, "error: retrieving container\n");
        return 1;
    }

    char cmd[11][128];
    if (build_exec_command(container, &cmd) != 0) {
        fprintf(stderr, "error: building exec command\n");
        return 1;
    }
 
    execv(cmd[0], cmd);
    fprintf(stderr, "error: exec: %s\n", strerror(errno));

    return 1;
}
