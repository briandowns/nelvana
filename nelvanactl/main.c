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

#include <ctype.h>
#include <errno.h>
#include <inttypes.h>
#include <stdbool.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

#include <curl/curl.h>
#include <jansson.h>
#include <papago.h>
#include <rattler.h>

#include "fort.h"
#include "../nelvana.h"

#define STR1(x) #x
#define STR(x) STR1(x)

typedef enum {
    HTTP_GET,
    HTTP_POST,
    HTTP_PUT,
    HTTP_DELETE
} http_method;

typedef struct {
    char *body;
    long status_code;
    CURLcode curl_code;
} http_resp;

struct resp_buffer {
    char *memory;
    size_t size;
};

static const char *server = NULL;
static const char *token = NULL;
static const char *ca_cert = NULL;

static size_t
write_callback(void *contents, size_t size, size_t nmemb, void *user_data)
{
    size_t realsize = size * nmemb;
    struct resp_buffer *mem = (struct resp_buffer *)user_data;

    char *ptr = realloc(mem->memory, mem->size + realsize + 1);
    if (ptr == NULL) {
        return 0;
    }

    mem->memory = ptr;
    memcpy(&(mem->memory[mem->size]), contents, realsize);
    mem->size += realsize;
    mem->memory[mem->size] = 0;

    return realsize;
}

http_resp*
api_request(const char *url, http_method method, const char *token, const char *payload)
{
    http_resp *response = malloc(sizeof(http_resp));
    if (response == NULL) {
        return NULL;
    }

    response->body = NULL;
    response->status_code = 0;
    response->curl_code = CURLE_OK;

    struct resp_buffer chunk = {0};
    chunk.memory = malloc(1);
    if (chunk.memory == NULL) {
        free(response);
        return NULL;
    }
    chunk.size = 0;

    CURL *curl = curl_easy_init();
    if (curl == NULL) {
        free(chunk.memory);
        free(response);
        return NULL;
    }

    curl_easy_setopt(curl, CURLOPT_URL, url);

    struct curl_slist *headers = NULL;
    headers = curl_slist_append(headers, "Content-Type: application/json");
    headers = curl_slist_append(headers, "Accept: application/json");

    if (token) {
        char auth_header[512];
        snprintf(auth_header, sizeof(auth_header), "X-Nelvana-Token: %s", token);
        headers = curl_slist_append(headers, auth_header);
    }
    curl_easy_setopt(curl, CURLOPT_HTTPHEADER, headers);

    switch (method) {
        case HTTP_POST:
            curl_easy_setopt(curl, CURLOPT_POST, 1L);
            if (payload != NULL) {
                curl_easy_setopt(curl, CURLOPT_POSTFIELDS, payload);
            }
            break;
        case HTTP_PUT:
            curl_easy_setopt(curl, CURLOPT_CUSTOMREQUEST, "PUT");
            if (payload) {
                curl_easy_setopt(curl, CURLOPT_POSTFIELDS, payload);
            }
            break;
        case HTTP_DELETE:
            curl_easy_setopt(curl, CURLOPT_CUSTOMREQUEST, "DELETE");
            break;
        case HTTP_GET:
        default:
            break;
    }

    curl_easy_setopt(curl, CURLOPT_WRITEFUNCTION, write_callback);
    curl_easy_setopt(curl, CURLOPT_WRITEDATA, (void *)&chunk);

    CURLcode res = curl_easy_perform(curl);
    response->curl_code = res;

    if (res == CURLE_OK) {
        curl_easy_getinfo(curl, CURLINFO_RESPONSE_CODE, &response->status_code);
        response->body = chunk.memory;
    } else {
        free(chunk.memory);
        response->body = NULL;
    }

    curl_slist_free_all(headers);
    curl_easy_cleanup(curl);

    return response;
}

static void
free_http_response(http_resp *resp)
{
    if (resp != NULL) {
        free(resp->body);
        free(resp);
    }
}

static uint8_t
base_flag_config()
{
    server = getenv("NELVANA_SERVER");
    if (server == NULL || strlen(server) == 0) {
        fprintf(stderr, "error: NELVANA_SERVER env var not set\n");
        return 1;
    }

    token = getenv("NELVANA_TOKEN");
    if (server == NULL || strlen(server) == 0) {
        fprintf(stderr, "error: NELVANA_TOKEN env var not set\n");
        return 1;
    }

    ca_cert = getenv("NELVANA_CA_CERT");
    if (server == NULL || strlen(server) == 0) {
        fprintf(stderr, "error: NELVANA_CA_CERT env var not set\n");
        return 1;
    }

    return 0;
}

static char*
read_key_file(const char *path)
{
    FILE *f = fopen(path, "r");
    if (f == NULL) {
        fprintf(stderr, "error: %s: %s\n", path, strerror(errno));
        return NULL;
    }

    char *buf = malloc(8193);
    if (buf == NULL) {
        fclose(f);
        return NULL;
    }

    size_t n = fread(buf, 1, 8192, f);
    int failed = ferror(f);
    int toolong = (n == 8192 && fgetc(f) != EOF);
    fclose(f);

    if (failed || toolong) {
        fprintf(stderr, "error: could not read key (too large?)\n");
        free(buf);
        return NULL;
    }

    while (n > 0 && isspace((unsigned char)buf[n - 1])) {
        n--;
    }
    buf[n] = '\0';

    if (n == 0) {
        fprintf(stderr, "error: key file is empty\n");
        free(buf);
        return NULL;
    }

    return buf;
}

static uint8_t
post_json(const char *url, const char *body)
{
    http_resp *res = api_request(url, HTTP_POST, token, body);
    if (res == NULL) {
        fprintf(stderr, "error: request failed\n");
        return 1;
    }

    if (res->body != NULL) {
        printf("%s\n", res->body);
    }
    free_http_response(res);

    return 0;
}

static void
user_add_cmd(rattler_cmd *cmd, int argc, char **argv)
{
    if (base_flag_config() != 0) {
        return;
    }

    const char *add_item = argv[0];

    const char *key_path = rattler_flag_string(cmd, "key-path");
    if (strlen(key_path) == 0) {
        fprintf(stderr, "error: key path not specified\n");
        return;
    }

    const char *fingerprint = rattler_flag_string(cmd, "fingerprint");
    if (strlen(fingerprint) == 0) {
        fprintf(stderr, "error: fingerprint not specified\n");
        return;
    }

    char *key = read_key_file(key_path);
    if (key == NULL) {
        return;
    }

    if (strcmp(add_item, "user") == 0) {
        const char *email = rattler_flag_string(cmd, "email");
        const char *first_name = rattler_flag_string(cmd, "first-name");
        const char *last_name = rattler_flag_string(cmd, "last-name");

        http_resp *res = api_request("http://192.168.122.81:8080" API_USER, HTTP_POST, token, NULL);
        if (res == NULL) {
            fprintf(stderr, "error: failed to retrieve user\n");
            return;
        }

        if (res != NULL) {
            if (res->body) {
                post_json("http://192.168.122.81:8080" API_USER, res->body);
            }
            free_http_response(res);
        }

        return;

    } else if (strcmp(add_item, "key") == 0) {

    } else {
        fprintf(stderr, "error: unknown resource\n");
        return;
    }
}

static void
user_del_cmd(rattler_cmd *cmd, int argc, char **argv)
{
    if (argc < 1) {
        fprintf(stderr, "error: missing subcommand\n");
        return;
    }

    if (base_flag_config() != 0) {
        return;
    }

    const char *del_item = argv[0];

    if (strcmp(del_item, "user") == 0) {

    } else if (strcmp(del_item, "key") == 0) {

    } else {
        fprintf(stderr, "error: unknown resource\n");
        return;
    }
}

static void
list_cmd(rattler_cmd *cmd, int argc, char **argv)
{
    if (base_flag_config() != 0) {
        printf("XXX\n");
        return;
    }

    const char *user = rattler_flag_string(cmd, "user");
    const char *format = rattler_flag_string(cmd, "format");

    const char *list_item = argv[0];

    if (strcmp(list_item, "user") == 0) {
        const char *username = rattler_flag_string(cmd, "user");
        const char *user_id = rattler_flag_string(cmd, "user-id");
    } else if (strcmp(list_item, "users") == 0) {

        http_resp *res = api_request("http://192.168.122.81:8080" API_USERS, HTTP_GET, token, NULL);
        if (res == NULL) {
            fprintf(stderr, "error: failed to retrieve user\n");
            return;
        }

        if (res != NULL) {
            if (res->body != NULL) {
                ft_table_t *table = ft_create_table();
                ft_set_cell_prop(table, 0, FT_ANY_COLUMN, FT_CPROP_ROW_TYPE, FT_ROW_HEADER);
                ft_write_ln(table, "ID", "Username", "Email", "First Name", "Last Name");

                json_int_t id = 0;
                const char *public_key = NULL;
                const char *fingerprint = NULL;
                const char *un = NULL;
                const char *email = NULL;
                const char *first_name = NULL;
                const char *last_name = NULL;

                json_error_t error;
                json_t *json_body = json_loads(res->body, 0, &error);

                size_t index = 1;
                json_t *value;

                json_array_foreach(json_body, index, value) {
                    json_unpack(value, "{s:i, s:s, s:s, s:s, s:s}",
                        "id", &id,
                        "username", &un,
                        "email", &email,
                        "first_name", &first_name,
                        "last_name", &last_name);

                    char idstr[24];
                    snprintf(idstr, sizeof(idstr), "%" PRId64, (int64_t)id);

                    ft_write_ln(table, idstr, un, email, first_name, last_name);
                }

                const char *out = ft_to_string(table);
                if (out != NULL) {
                    printf("%s\n", out);
                }

                json_decref(json_body);
                ft_destroy_table(table);
            }
            free_http_response(res);
        }

        return;
    } else if (strcmp(list_item, "key") == 0) {
        return;
    } else if (strcmp(list_item, "keys") == 0) {
        if (base_flag_config() != 0) {
            return;
        }

        return;
    } else if (strcmp(list_item, "role") == 0) {
        if (base_flag_config() != 0) {
            return;
        }
        return;
    } else if (strcmp(list_item, "roles") == 0) {
        if (base_flag_config() != 0) {
            return;
        }
        return;
    } else {
        fprintf(stderr, "error: unknown resource\n");
        return;
    }
}


int
main(int argc, char **argv)
{
    curl_global_init(CURL_GLOBAL_DEFAULT);

   rattler_cmd *root = rattler_new_command(
        "nelvanactl [command]", "Nelvana Client CLI", "");
    rattler_set_version(root, STR(nelvanactl_version));
    rattler_persistent_bool(root, "verbose", 'v', false, "verbose output");

    rattler_cmd *add = rattler_new_command(
        "add [flags] [user]", "Add a resource",
        "Add a resource.\n"
        "\tuser: Add a user.\n"
        "\tkey: Add a key to a user\n"
        "\troles: Add a new role\n");
    add->cmd = user_add_cmd;
    rattler_flags_string(add, "username", 'u', "", "Username");
    rattler_flags_string(add, "email", 'e', "", "Email");
    rattler_flags_string(add, "first-name", 'f', "", "First Name");
    rattler_flags_string(add, "last-name", 'l', "", "Last Name");
    rattler_flags_string(add, "fingerprint", 'F', "", "Key Fingerprint");
    rattler_flags_string(add, "key-path", 'k', "", "Key Path");
    rattler_mark_flags_required_together(add, "username", "first-name",
        "last-name", "fingerprint", "key-path", NULL);

    rattler_cmd *del = rattler_new_command(
        "delete [flags] [key]", "Delete a resource",
        "Delete a user.\nAlso callable as: rm del");
    del->cmd = user_del_cmd;
    rattler_add_alias(del, "rm");
    rattler_add_alias(del, "del");
    rattler_flags_string(del, "user-id", 'u', "", "User ID");
    rattler_flags_string(del, "key-id", 'k', "", "Key ID");

    rattler_cmd *list = rattler_new_command(
        "list [flags] [resource]", "List resources",
        "List resources.\nAlso callable as: ls");
    list->cmd = list_cmd;
    rattler_add_alias(list, "ls");
    rattler_set_args(list, 1, 1);
    rattler_flags_string(list, "uid", 'u', "", "User ID");
    rattler_flags_string(list, "username", 'n', "", "Username");
    rattler_flags_string(list, "format", 'f', "table",
        "Format output (json, yaml, table (default))");

    rattler_add_command(root, add);
    rattler_add_command(root, del);
    rattler_add_command(root, list);

    if (rattler_execute(root, argc, argv) != 0) {
        goto CLEANUP;
        return 1;
    }

CLEANUP:
    curl_global_cleanup();
    rattler_free(root);

    return 0;
}

