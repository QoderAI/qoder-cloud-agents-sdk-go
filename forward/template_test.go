package forward_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"reflect"
	"testing"

	"github.com/QoderAI/qoder-cloud-agents-sdk-go/convention/apijson"
	"github.com/QoderAI/qoder-cloud-agents-sdk-go/convention/param"
	forward "github.com/QoderAI/qoder-cloud-agents-sdk-go/forward"
)

func TestTemplateAPIContracts(t *testing.T) {
	t.Run("List", func(t *testing.T) {
		for _, status := range []int{200, 400} {
			t.Run(statusName(status), func(t *testing.T) {
				client := contractClient(t, "listTemplates", status)
				res, err := client.Templates.List(context.Background(), contractParams[forward.TemplateListParams](t, "listTemplates"))
				checkError(t, status, err)
				if status == 200 {
					checkDecoded(t, res)
				}
			})
		}
	})
	t.Run("New", func(t *testing.T) {
		for _, status := range []int{200, 400} {
			t.Run(statusName(status), func(t *testing.T) {
				client := contractClient(t, "createTemplate", status)
				res, err := client.Templates.New(context.Background(), contractParams[forward.TemplateNewParams](t, "createTemplate"))
				checkError(t, status, err)
				if status == 200 {
					checkDecoded(t, res)
				}
			})
		}
	})
	t.Run("Get", func(t *testing.T) {
		for _, status := range []int{200, 400} {
			t.Run(statusName(status), func(t *testing.T) {
				client := contractClient(t, "getTemplate", status)
				res, err := client.Templates.Get(context.Background(), pathSegment)
				checkError(t, status, err)
				if status == 200 {
					checkDecoded(t, res)
				}
			})
		}
	})
	t.Run("Update", func(t *testing.T) {
		for _, status := range []int{200, 400} {
			t.Run(statusName(status), func(t *testing.T) {
				client := contractClient(t, "updateTemplate", status)
				res, err := client.Templates.Update(context.Background(), pathSegment, contractParams[forward.TemplateUpdateParams](t, "updateTemplate"))
				checkError(t, status, err)
				if status == 200 {
					checkDecoded(t, res)
				}
			})
		}
	})
	t.Run("Archive", func(t *testing.T) {
		for _, status := range []int{200, 400} {
			t.Run(statusName(status), func(t *testing.T) {
				client := contractClient(t, "archiveTemplate", status)
				res, err := client.Templates.Archive(context.Background(), pathSegment, contractParams[forward.TemplateArchiveParams](t, "archiveTemplate"))
				checkError(t, status, err)
				if status == 200 {
					checkDecoded(t, res)
				}
			})
		}
	})
	t.Run("Clone", func(t *testing.T) {
		for _, status := range []int{200, 400} {
			t.Run(statusName(status), func(t *testing.T) {
				client := contractClient(t, "cloneTemplate", status)
				res, err := client.Templates.Clone(context.Background(), pathSegment, contractParams[forward.TemplateCloneParams](t, "cloneTemplate"))
				checkError(t, status, err)
				if status == 200 {
					checkDecoded(t, res)
				}
			})
		}
	})
}

func TestTemplateScheduleScopeAPIContracts(t *testing.T) {
	for _, tc := range []struct {
		name   string
		config forward.ManagedToolConfigParam
		want   string
	}{
		{"omit", forward.ManagedToolConfigParam{}, ""},
		{"keep_scope", forward.ManagedToolConfigParam{EnabledTools: []string{"schedule", "drive"}}, `{"enabled_tools":["schedule","drive"]}`},
		{"identity", forward.ManagedToolConfigParam{EnabledTools: []string{"schedule"}, Schedule: forward.ManagedToolScheduleConfigParam{AccessScope: forward.String("identity")}}, `{"enabled_tools":["schedule"],"schedule":{"access_scope":"identity"}}`},
		{"template", forward.ManagedToolConfigParam{EnabledTools: []string{"schedule"}, Schedule: forward.ManagedToolScheduleConfigParam{AccessScope: forward.String("template")}}, `{"enabled_tools":["schedule"],"schedule":{"access_scope":"template"}}`},
		{"reset_scope", forward.ManagedToolConfigParam{EnabledTools: []string{"schedule"}, Schedule: param.NullStruct[forward.ManagedToolScheduleConfigParam]()}, `{"enabled_tools":["schedule"],"schedule":null}`},
		{"empty_tools", forward.ManagedToolConfigParam{EnabledTools: []string{}}, `{"enabled_tools":[]}`},
		{"clear_config", param.NullStruct[forward.ManagedToolConfigParam](), `null`},
		{"empty_config", param.Override[forward.ManagedToolConfigParam](map[string]any{}), `{}`},
	} {
		for _, operationName := range []string{"create", "update"} {
			t.Run(operationName+"/"+tc.name, func(t *testing.T) {
				client := testClient(func(r *http.Request) (*http.Response, error) {
					wantPath := "/api/v1/forward/templates"
					if operationName == "update" {
						wantPath += "/tmpl_scope"
					}
					if r.Method != http.MethodPost || r.URL.Path != wantPath {
						t.Fatalf("unexpected request: %s %s", r.Method, r.URL)
					}
					var body map[string]json.RawMessage
					if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
						t.Fatal(err)
					}
					if tc.want == "" {
						if _, present := body["managed_tool_config"]; present {
							t.Fatal("omitted managed_tool_config was sent")
						}
					} else {
						assertTemplateScheduleJSON(t, body["managed_tool_config"], tc.want)
					}
					return reply(r, 200, `{"id":"tmpl_scope","managed_tool_config":{"enabled_tools":["schedule"],"schedule":{"access_scope":"template"}}}`), nil
				})
				var result *forward.Template
				var err error
				if operationName == "create" {
					result, err = client.Templates.New(context.Background(), forward.TemplateNewParams{
						Name:              "scope-test",
						Model:             forward.ModelConfigUnionParam{OfString: forward.String("ultimate")},
						EnvironmentID:     "env_scope",
						ManagedToolConfig: tc.config,
					})
				} else {
					result, err = client.Templates.Update(context.Background(), "tmpl_scope", forward.TemplateUpdateParams{ManagedToolConfig: tc.config})
				}
				if err != nil {
					t.Fatal(err)
				}
				if result.ManagedToolConfig.Schedule.AccessScope != "template" || !result.ManagedToolConfig.JSON.Schedule.Valid() || !result.ManagedToolConfig.Schedule.JSON.AccessScope.Valid() {
					t.Fatalf("scope response lost: %+v", result.ManagedToolConfig)
				}
			})
		}
	}
}

func TestTemplateScheduleScopeResponses(t *testing.T) {
	for _, tc := range []struct {
		name      string
		config    string
		wantScope string
		wantRaw   string
	}{
		{"omit", `{"enabled_tools":["schedule"]}`, "", ""},
		{"null", `{"enabled_tools":["schedule"],"schedule":null}`, "", "null"},
		{"identity", `{"enabled_tools":["schedule"],"schedule":{"access_scope":"identity"}}`, "identity", `{"access_scope":"identity"}`},
		{"template", `{"enabled_tools":["schedule"],"schedule":{"access_scope":"template","future":17},"future_config":true}`, "template", `{"access_scope":"template","future":17}`},
		{"future_scope", `{"enabled_tools":["schedule"],"schedule":{"access_scope":"future"}}`, "future", `{"access_scope":"future"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := testClient(func(r *http.Request) (*http.Response, error) {
				if r.Method != http.MethodGet || r.URL.Path != "/api/v1/forward/templates/tmpl_scope" {
					t.Fatalf("unexpected request: %s %s", r.Method, r.URL)
				}
				return reply(r, 200, `{"id":"tmpl_scope","managed_tool_config":`+tc.config+`}`), nil
			})
			result, err := client.Templates.Get(context.Background(), "tmpl_scope")
			if err != nil {
				t.Fatal(err)
			}
			config := result.ManagedToolConfig
			if config.Schedule.AccessScope != tc.wantScope || config.JSON.Schedule.Raw() != tc.wantRaw || config.RawJSON() != tc.config {
				t.Fatalf("scope response lost: %+v", config)
			}
			if tc.wantScope != "" && (!config.JSON.Schedule.Valid() || !config.Schedule.JSON.AccessScope.Valid() || config.Schedule.RawJSON() != tc.wantRaw) {
				t.Fatal("scope presence or raw JSON lost")
			}
			if tc.name == "template" && (config.Schedule.JSON.ExtraFields["future"].Raw() != "17" || config.JSON.ExtraFields["future_config"].Raw() != "true") {
				t.Fatal("unknown fields lost")
			}
		})
	}
}

func TestTemplateScheduleScopeParamRoundTrip(t *testing.T) {
	for _, raw := range []string{
		`{}`,
		`{"managed_tool_config":null}`,
		`{"a2a":null,"managed_tool_config":null}`,
		`{"managed_tool_config":{"enabled_tools":["schedule"]}}`,
		`{"managed_tool_config":{"enabled_tools":["schedule"],"schedule":null}}`,
		`{"managed_tool_config":{"enabled_tools":["schedule"],"schedule":{}}}`,
		`{"managed_tool_config":{"enabled_tools":["schedule"],"schedule":{"access_scope":"template","future":17},"future_config":true}}`,
		`{"managed_tool_config":{"enabled_tools":["schedule"],"schedule":{"access_scope":null}}}`,
		`{"managed_tool_config":{"enabled_tools":["schedule"],"schedule":{"access_scope":[]}}}`,
		`{"managed_tool_config":{"enabled_tools":["schedule"],"schedule":false}}`,
		`{"managed_tool_config":{"schedule":null}}`,
		`{"managed_tool_config":{"schedule":{"access_scope":"template"}}}`,
		`{"managed_tool_config":{}}`,
	} {
		t.Run(raw, func(t *testing.T) {
			var original map[string]json.RawMessage
			if err := json.Unmarshal([]byte(raw), &original); err != nil {
				t.Fatal(err)
			}
			var fields map[string]json.RawMessage
			if config, present := original["managed_tool_config"]; present {
				if err := json.Unmarshal(config, &fields); err != nil {
					t.Fatal(err)
				}
			}
			for _, decode := range []struct {
				name      string
				unmarshal func([]byte, any) error
			}{
				{"json", json.Unmarshal},
				{"apijson", apijson.Unmarshal},
			} {
				for _, params := range []any{&forward.TemplateNewParams{}, &forward.TemplateUpdateParams{}} {
					t.Run(decode.name+"/"+reflect.TypeOf(params).Elem().Name(), func(t *testing.T) {
						if err := decode.unmarshal([]byte(raw), params); err != nil {
							t.Fatal(err)
						}
						config := reflect.ValueOf(params).Elem().FieldByName("ManagedToolConfig").Interface().(forward.ManagedToolConfigParam)
						if param.IsNull(config) != (string(original["managed_tool_config"]) == "null") {
							t.Fatal("managed_tool_config null state lost")
						}
						if param.IsNull(config.Schedule) != (string(fields["schedule"]) == "null") {
							t.Fatal("schedule null state lost")
						}
						if string(original["a2a"]) == "null" && !param.IsNull(reflect.ValueOf(params).Elem().FieldByName("A2A").Interface()) {
							t.Fatal("a2a null state lost")
						}
						assertTemplateManagedToolConfigJSON(t, params, string(original["managed_tool_config"]))
					})
				}
			}
		})
	}
}

func TestTemplateScheduleScopeParamEdits(t *testing.T) {
	for _, decode := range []struct {
		name      string
		unmarshal func([]byte, any) error
	}{
		{"json", json.Unmarshal},
		{"apijson", apijson.Unmarshal},
	} {
		for _, params := range []any{&forward.TemplateNewParams{}, &forward.TemplateUpdateParams{}} {
			t.Run(decode.name+"/"+reflect.TypeOf(params).Elem().Name(), func(t *testing.T) {
				config := reflect.ValueOf(params).Elem().FieldByName("ManagedToolConfig").Addr().Interface().(*forward.ManagedToolConfigParam)
				if err := decode.unmarshal([]byte(`{"managed_tool_config":null}`), params); err != nil {
					t.Fatal(err)
				}
				if !param.IsNull(*config) {
					t.Fatal("managed_tool_config null state lost")
				}
				*config = forward.ManagedToolConfigParam{}
				assertTemplateManagedToolConfigJSON(t, params, "")
				*config = forward.ManagedToolConfigParam{EnabledTools: []string{"schedule"}}
				assertTemplateManagedToolConfigJSON(t, params, `{"enabled_tools":["schedule"]}`)
				if err := decode.unmarshal([]byte(`{"managed_tool_config":{"enabled_tools":["schedule"],"schedule":null}}`), params); err != nil {
					t.Fatal(err)
				}
				if !param.IsNull(config.Schedule) {
					t.Fatal("schedule null state lost")
				}
				config.Schedule = forward.ManagedToolScheduleConfigParam{}
				assertTemplateManagedToolConfigJSON(t, params, `{"enabled_tools":["schedule"]}`)
				config.Schedule = forward.ManagedToolScheduleConfigParam{AccessScope: forward.String("template")}
				assertTemplateManagedToolConfigJSON(t, params, `{"enabled_tools":["schedule"],"schedule":{"access_scope":"template"}}`)
				if err := decode.unmarshal([]byte(`{"managed_tool_config":{"enabled_tools":["schedule"],"schedule":null}}`), params); err != nil {
					t.Fatal(err)
				}
				if err := decode.unmarshal([]byte(`{"managed_tool_config":{"enabled_tools":["schedule"]}}`), params); err != nil {
					t.Fatal(err)
				}
				if !param.IsOmitted(config.Schedule) {
					t.Fatal("stale schedule null state retained")
				}
				assertTemplateManagedToolConfigJSON(t, params, `{"enabled_tools":["schedule"]}`)
				if err := decode.unmarshal([]byte(`{"managed_tool_config":{"enabled_tools":["schedule"],"schedule":{"access_scope":"identity"}}}`), params); err != nil {
					t.Fatal(err)
				}
				assertTemplateManagedToolConfigJSON(t, params, `{"enabled_tools":["schedule"],"schedule":{"access_scope":"identity"}}`)
				config.SetExtraFields(map[string]any{"schedule": map[string]any{"access_scope": "template"}})
				assertTemplateManagedToolConfigJSON(t, params, `{"enabled_tools":["schedule"],"schedule":{"access_scope":"template"}}`)
			})
		}
	}
}

func TestTemplateScheduleScopeServerValidation(t *testing.T) {
	called := false
	const message = "managed_tool_config.schedule.access_scope must be identity or template"
	client := testClient(func(r *http.Request) (*http.Response, error) {
		called = true
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatal(err)
		}
		assertTemplateScheduleJSON(t, body, `{"managed_tool_config":{"enabled_tools":["schedule"],"schedule":{"access_scope":"invalid"}}}`)
		return reply(r, 400, `{"type":"error","error":{"type":"invalid_request_error","message":"`+message+`"}}`), nil
	})
	_, err := client.Templates.Update(context.Background(), "tmpl_scope", forward.TemplateUpdateParams{
		ManagedToolConfig: forward.ManagedToolConfigParam{EnabledTools: []string{"schedule"}, Schedule: forward.ManagedToolScheduleConfigParam{AccessScope: forward.String("invalid")}},
	})
	var apiError *forward.Error
	if !errors.As(err, &apiError) || apiError.StatusCode != 400 || apiError.Type() != "invalid_request_error" || apiError.Code != "" || apiError.Message != message || apiError.RequestID != "req_contract" {
		t.Fatalf("unexpected API error: %v", err)
	}
	if !called {
		t.Fatal("scope validation must remain server-side")
	}
}

func assertTemplateManagedToolConfigJSON(t *testing.T, params any, expected string) {
	t.Helper()
	encoded, err := json.Marshal(params)
	if err != nil {
		t.Fatal(err)
	}
	var body map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &body); err != nil {
		t.Fatal(err)
	}
	if expected == "" {
		if _, present := body["managed_tool_config"]; present {
			t.Fatal("omitted managed_tool_config was sent")
		}
		return
	}
	assertTemplateScheduleJSON(t, body["managed_tool_config"], expected)
}

func assertTemplateScheduleJSON(t *testing.T, raw []byte, expected string) {
	t.Helper()
	var actual, want any
	if err := json.Unmarshal(raw, &actual); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(expected), &want); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(actual, want) {
		t.Fatalf("got %s want %s", raw, expected)
	}
}

func TestTemplateTunnelBinding(t *testing.T) {
	for _, tc := range []struct {
		name   string
		params any
		want   string
	}{
		{"new", forward.TemplateNewParams{TunnelID: forward.String("tnl_one")}, `"tnl_one"`},
		{"keep", forward.TemplateUpdateParams{}, ""},
		{"replace", forward.TemplateUpdateParams{TunnelID: forward.String("tnl_two")}, `"tnl_two"`},
		{"clear", forward.TemplateUpdateParams{TunnelID: param.Null[string]()}, "null"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := json.Marshal(tc.params)
			if err != nil {
				t.Fatal(err)
			}
			var body map[string]json.RawMessage
			if err := json.Unmarshal(raw, &body); err != nil {
				t.Fatal(err)
			}
			if got := string(body["tunnel_id"]); got != tc.want {
				t.Fatalf("got %q want %q", got, tc.want)
			}
		})
	}
	var result forward.Template
	if err := json.Unmarshal([]byte(`{"id":"tmpl_one","tunnel_id":"tnl_one"}`), &result); err != nil {
		t.Fatal(err)
	}
	if result.TunnelID != "tnl_one" || !result.JSON.TunnelID.Valid() {
		t.Fatalf("tunnel_id=%q", result.TunnelID)
	}
}
