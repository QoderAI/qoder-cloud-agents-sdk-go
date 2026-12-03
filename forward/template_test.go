package forward_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"reflect"
	"testing"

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

func TestTemplateScheduleScopeAPIContracts(test *testing.T) {
	for _, testCase := range []struct {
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
			test.Run(operationName+"/"+testCase.name, func(test *testing.T) {
				client := testClient(func(request *http.Request) (*http.Response, error) {
					wantPath := "/api/v1/forward/templates"
					if operationName == "update" {
						wantPath += "/tmpl_scope"
					}
					if request.Method != http.MethodPost || request.URL.Path != wantPath {
						test.Fatalf("unexpected request: %s %s", request.Method, request.URL)
					}
					var body map[string]json.RawMessage
					if err := json.NewDecoder(request.Body).Decode(&body); err != nil {
						test.Fatal(err)
					}
					if testCase.want == "" {
						if _, present := body["managed_tool_config"]; present {
							test.Fatal("omitted managed_tool_config was sent")
						}
					} else {
						assertTemplateScheduleJSON(test, body["managed_tool_config"], testCase.want)
					}
					return reply(request, 200, `{"id":"tmpl_scope","managed_tool_config":{"enabled_tools":["schedule"],"schedule":{"access_scope":"template"}}}`), nil
				})
				var result *forward.Template
				var err error
				if operationName == "create" {
					result, err = client.Templates.New(context.Background(), forward.TemplateNewParams{
						Name:              "scope-test",
						Model:             forward.ModelConfigUnionParam{OfString: forward.String("ultimate")},
						EnvironmentID:     "env_scope",
						ManagedToolConfig: testCase.config,
					})
				} else {
					result, err = client.Templates.Update(context.Background(), "tmpl_scope", forward.TemplateUpdateParams{ManagedToolConfig: testCase.config})
				}
				if err != nil {
					test.Fatal(err)
				}
				if result.ManagedToolConfig.Schedule.AccessScope != "template" || !result.ManagedToolConfig.JSON.Schedule.Valid() || !result.ManagedToolConfig.Schedule.JSON.AccessScope.Valid() {
					test.Fatalf("scope response lost: %+v", result.ManagedToolConfig)
				}
			})
		}
	}
}

func TestTemplateScheduleScopeResponses(test *testing.T) {
	for _, testCase := range []struct {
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
		test.Run(testCase.name, func(test *testing.T) {
			client := testClient(func(request *http.Request) (*http.Response, error) {
				if request.Method != http.MethodGet || request.URL.Path != "/api/v1/forward/templates/tmpl_scope" {
					test.Fatalf("unexpected request: %s %s", request.Method, request.URL)
				}
				return reply(request, 200, `{"id":"tmpl_scope","managed_tool_config":`+testCase.config+`}`), nil
			})
			result, err := client.Templates.Get(context.Background(), "tmpl_scope")
			if err != nil {
				test.Fatal(err)
			}
			config := result.ManagedToolConfig
			if config.Schedule.AccessScope != testCase.wantScope || config.JSON.Schedule.Raw() != testCase.wantRaw || config.RawJSON() != testCase.config {
				test.Fatalf("scope response lost: %+v", config)
			}
			if testCase.wantScope != "" && (!config.JSON.Schedule.Valid() || !config.Schedule.JSON.AccessScope.Valid() || config.Schedule.RawJSON() != testCase.wantRaw) {
				test.Fatal("scope presence or raw JSON lost")
			}
			if testCase.name == "template" && (config.Schedule.JSON.ExtraFields["future"].Raw() != "17" || config.JSON.ExtraFields["future_config"].Raw() != "true") {
				test.Fatal("unknown fields lost")
			}
		})
	}
}

func TestTemplateScheduleScopeParamRoundTrip(test *testing.T) {
	for _, raw := range []string{
		`{"managed_tool_config":{"enabled_tools":["schedule"]}}`,
		`{"managed_tool_config":{"enabled_tools":["schedule"],"schedule":null}}`,
		`{"managed_tool_config":{"enabled_tools":["schedule"],"schedule":{}}}`,
		`{"managed_tool_config":{"enabled_tools":["schedule"],"schedule":{"access_scope":"template","future":17},"future_config":true}}`,
		`{"managed_tool_config":{"enabled_tools":["schedule"],"schedule":{"access_scope":null}}}`,
		`{"managed_tool_config":{"enabled_tools":["schedule"],"schedule":{"access_scope":[]}}}`,
		`{"managed_tool_config":{"enabled_tools":["schedule"],"schedule":false}}`,
		`{"managed_tool_config":{"schedule":{"access_scope":"template"}}}`,
		`{"managed_tool_config":{}}`,
	} {
		test.Run(raw, func(test *testing.T) {
			for _, params := range []any{&forward.TemplateNewParams{}, &forward.TemplateUpdateParams{}} {
				if err := json.Unmarshal([]byte(raw), params); err != nil {
					test.Fatal(err)
				}
				encoded, err := json.Marshal(params)
				if err != nil {
					test.Fatal(err)
				}
				var body map[string]json.RawMessage
				if err := json.Unmarshal(encoded, &body); err != nil {
					test.Fatal(err)
				}
				var original map[string]json.RawMessage
				if err := json.Unmarshal([]byte(raw), &original); err != nil {
					test.Fatal(err)
				}
				assertTemplateScheduleJSON(test, body["managed_tool_config"], string(original["managed_tool_config"]))
			}
		})
	}
	var params forward.TemplateUpdateParams
	if err := json.Unmarshal([]byte(`{"managed_tool_config":{"enabled_tools":["schedule"],"schedule":null}}`), &params); err != nil {
		test.Fatal(err)
	}
	params.ManagedToolConfig.Schedule = forward.ManagedToolScheduleConfigParam{AccessScope: forward.String("template")}
	encoded, err := json.Marshal(params)
	if err != nil {
		test.Fatal(err)
	}
	assertTemplateScheduleJSON(test, encoded, `{"managed_tool_config":{"enabled_tools":["schedule"],"schedule":{"access_scope":"template"}}}`)
	if err := json.Unmarshal([]byte(`{"managed_tool_config":{"enabled_tools":["schedule"],"schedule":{"access_scope":"identity"}}}`), &params); err != nil {
		test.Fatal(err)
	}
	encoded, err = json.Marshal(params)
	if err != nil {
		test.Fatal(err)
	}
	assertTemplateScheduleJSON(test, encoded, `{"managed_tool_config":{"enabled_tools":["schedule"],"schedule":{"access_scope":"identity"}}}`)
	params.ManagedToolConfig.SetExtraFields(map[string]any{"schedule": map[string]any{"access_scope": "template"}})
	encoded, err = json.Marshal(params)
	if err != nil {
		test.Fatal(err)
	}
	assertTemplateScheduleJSON(test, encoded, `{"managed_tool_config":{"enabled_tools":["schedule"],"schedule":{"access_scope":"template"}}}`)
}

func TestTemplateScheduleScopeServerValidation(test *testing.T) {
	called := false
	client := testClient(func(request *http.Request) (*http.Response, error) {
		called = true
		body, err := io.ReadAll(request.Body)
		if err != nil {
			test.Fatal(err)
		}
		assertTemplateScheduleJSON(test, body, `{"managed_tool_config":{"enabled_tools":["schedule"],"schedule":{"access_scope":"invalid"}}}`)
		return reply(request, 400, `{"code":"invalid_access_scope","message":"invalid access_scope"}`), nil
	})
	_, err := client.Templates.Update(context.Background(), "tmpl_scope", forward.TemplateUpdateParams{
		ManagedToolConfig: forward.ManagedToolConfigParam{EnabledTools: []string{"schedule"}, Schedule: forward.ManagedToolScheduleConfigParam{AccessScope: forward.String("invalid")}},
	})
	var apiError *forward.Error
	if !errors.As(err, &apiError) || apiError.StatusCode != 400 || apiError.Code != "invalid_access_scope" || apiError.RequestID != "req_contract" {
		test.Fatalf("unexpected API error: %v", err)
	}
	if !called {
		test.Fatal("scope validation must remain server-side")
	}
}

func assertTemplateScheduleJSON(test *testing.T, raw []byte, expected string) {
	test.Helper()
	var actual, want any
	if err := json.Unmarshal(raw, &actual); err != nil {
		test.Fatal(err)
	}
	if err := json.Unmarshal([]byte(expected), &want); err != nil {
		test.Fatal(err)
	}
	if !reflect.DeepEqual(actual, want) {
		test.Fatalf("got %s want %s", raw, expected)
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
