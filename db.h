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

#ifndef __DB_H
#define __DB_H

#include "nelvana.h"
#include <stdbool.h>
#include <stdint.h>
#include <time.h>

#define DB_PATH "/usr/local/var/db/nelvana.db"

typedef struct {
    uint64_t id;
    time_t created_at;
    time_t updated_at;

    char *name;
    char *description;
} role_t;

typedef struct {
    uint64_t id;
    time_t created_at;
    time_t updated_at;

    char *username;
    char *email;
    char *first_name;
    char *last_name;
    char *token;
    char *password_hash;
    uint64_t role_id;
} user_t;

typedef struct {
    uint64_t id;
    time_t created_at;
    time_t updated_at;

    char public_key[DEFAULT_KEY_SIZE];
    char fingerprint[65];
    uint64_t user_id;
} ssh_key_t;

typedef struct {
    uint64_t id;
    time_t created_at;
    time_t updated_at;

    char name[256];
    char version[64];
    bool is_linux;
} image_t;

typedef struct {
    uint64_t id;
    time_t created_at;
    time_t updated_at;

    char name[256];
    char exec_path[256];
    char container_id[64];
    char image_name[256];
    bool persistent;
    bool active;
    time_t last_started_at;
    time_t last_stopped_at;
    uint64_t user_id;
    uint64_t ssh_key_id;
    uint64_t image_id;
} container_t;

uint8_t
db_init(const char *path);

void
db_close(void);

uint8_t
db_user_add(user_t *user);

void
db_user_free(user_t *user);

void
db_users_free(user_t *users, size_t count);

user_t*
db_users_all(size_t *count);

user_t*
db_user_get_by_id(const uint64_t id);

uint8_t
db_user_list(void);

uint8_t
db_user_delete(const uint64_t id);

void
db_role_free(role_t *role);

uint8_t
db_role_add(role_t *role);

void
db_roles_free(role_t *roles, size_t count);

role_t*
db_roles_all(size_t *count);

role_t*
db_role_get_by_id(const uint64_t id);

uint8_t
db_role_list(void);

uint8_t
db_role_delete(const uint64_t id);

uint8_t
db_key_add(const char *username, const char *public_key,
           const char *fingerprint);

ssh_key_t*
db_key_get_by_username(const char *username);

ssh_key_t*
db_key_get_by_fingerprint(const char *fingerprint);

uint8_t
db_key_del(const char *fingerprint);

container_t*
db_container_get_by_user_id(const uint64_t id);

#endif /** end __DB_H */

