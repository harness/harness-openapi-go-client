package nextgen

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/antihax/optional"
)

func newScopedPipelineTestClient(server *httptest.Server) (*APIClient, context.Context) {
	cfg := NewConfiguration()
	cfg.BasePath = server.URL
	cfg.HTTPClient.RetryMax = 0
	client := NewAPIClient(cfg)
	ctx := context.WithValue(context.Background(), ContextAPIKey, APIKey{Key: "test-key"})
	return client, ctx
}

func checkScopedPipelineRequest(t *testing.T, r *http.Request, method, path string) {
	t.Helper()
	if r.Method != method {
		t.Errorf("method = %s, want %s", r.Method, method)
	}
	if r.URL.Path != path {
		t.Errorf("path = %s, want %s", r.URL.Path, path)
	}
	if got := r.Header.Get("Harness-Account"); got != "example_account" {
		t.Errorf("Harness-Account = %q, want example_account", got)
	}
	if got := r.Header.Get("x-api-key"); got != "test-key" {
		t.Errorf("x-api-key was not propagated")
	}
}

func writeScopedPipelineResponse(t *testing.T, w http.ResponseWriter, status int, body string) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if body != "" {
		if _, err := w.Write([]byte(body)); err != nil {
			t.Errorf("write response: %v", err)
		}
	}
}

func TestScopedPipelineCRUD(t *testing.T) {
	for _, scope := range []string{"account", "org"} {
		t.Run(scope, func(t *testing.T) {
			basePath := "/v1/pipelines"
			if scope == "org" {
				basePath = "/v1/orgs/example_org/pipelines"
			}
			var calls []string
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls = append(calls, r.Method)
				switch r.Method {
				case http.MethodPost:
					checkScopedPipelineRequest(t, r, r.Method, basePath)
					var body PipelineCreateRequestBody
					if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
						t.Errorf("decode create body: %v", err)
					}
					if body.Identifier != "pipe" || body.Version != "1" {
						t.Errorf("create body = %#v", body)
					}
					writeScopedPipelineResponse(t, w, http.StatusCreated, `{"identifier":"pipe"}`)
				case http.MethodGet:
					checkScopedPipelineRequest(t, r, r.Method, basePath+"/pipe")
					writeScopedPipelineResponse(t, w, http.StatusOK, `{"identifier":"pipe","pipeline_yaml":"version: 1"}`)
				case http.MethodPut:
					checkScopedPipelineRequest(t, r, r.Method, basePath+"/pipe")
					var body PipelineUpdateRequestBody
					if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
						t.Errorf("decode update body: %v", err)
					}
					if body.Identifier != "pipe" || body.Name != "updated" {
						t.Errorf("update body = %#v", body)
					}
					writeScopedPipelineResponse(t, w, http.StatusOK, `{"identifier":"pipe"}`)
				case http.MethodDelete:
					checkScopedPipelineRequest(t, r, r.Method, basePath+"/pipe")
					writeScopedPipelineResponse(t, w, http.StatusNoContent, "")
				default:
					t.Errorf("unexpected method %s", r.Method)
				}
			}))
			defer server.Close()
			client, ctx := newScopedPipelineTestClient(server)
			createBody := PipelineCreateRequestBody{Identifier: "pipe", Name: "pipeline", PipelineYaml: "version: 1", Version: "1"}
			updateBody := PipelineUpdateRequestBody{Identifier: "pipe", Name: "updated", PipelineYaml: "version: 1", Version: "1"}

			if scope == "account" {
				if _, _, err := client.AccountPipelinesApi.CreatePipelineAcc(ctx, createBody, &AccountPipelinesApiCreatePipelineAccOpts{HarnessAccount: optional.NewString("example_account")}); err != nil {
					t.Fatalf("create pipeline: %v", err)
				}
				getResp, _, err := client.AccountPipelinesApi.GetPipelineAcc(ctx, "pipe", &AccountPipelinesApiGetPipelineAccOpts{HarnessAccount: optional.NewString("example_account")})
				if err != nil {
					t.Fatalf("get pipeline: %v", err)
				}
				if getResp.Identifier != "pipe" || getResp.PipelineYaml != "version: 1" {
					t.Errorf("get response = %#v", getResp)
				}
				if _, _, err := client.AccountPipelinesApi.UpdatePipelineAcc(ctx, updateBody, "pipe", &AccountPipelinesApiUpdatePipelineAccOpts{HarnessAccount: optional.NewString("example_account")}); err != nil {
					t.Fatalf("update pipeline: %v", err)
				}
				if _, err := client.AccountPipelinesApi.DeletePipelineAcc(ctx, "pipe", &AccountPipelinesApiDeletePipelineAccOpts{HarnessAccount: optional.NewString("example_account")}); err != nil {
					t.Fatalf("delete pipeline: %v", err)
				}
			} else {
				if _, _, err := client.OrgPipelinesApi.CreatePipelineOrg(ctx, createBody, "example_org", &OrgPipelinesApiCreatePipelineOrgOpts{HarnessAccount: optional.NewString("example_account")}); err != nil {
					t.Fatalf("create pipeline: %v", err)
				}
				getResp, _, err := client.OrgPipelinesApi.GetPipelineOrg(ctx, "example_org", "pipe", &OrgPipelinesApiGetPipelineOrgOpts{HarnessAccount: optional.NewString("example_account")})
				if err != nil {
					t.Fatalf("get pipeline: %v", err)
				}
				if getResp.Identifier != "pipe" || getResp.PipelineYaml != "version: 1" {
					t.Errorf("get response = %#v", getResp)
				}
				if _, _, err := client.OrgPipelinesApi.UpdatePipelineOrg(ctx, updateBody, "example_org", "pipe", &OrgPipelinesApiUpdatePipelineOrgOpts{HarnessAccount: optional.NewString("example_account")}); err != nil {
					t.Fatalf("update pipeline: %v", err)
				}
				if _, err := client.OrgPipelinesApi.DeletePipelineOrg(ctx, "example_org", "pipe", &OrgPipelinesApiDeletePipelineOrgOpts{HarnessAccount: optional.NewString("example_account")}); err != nil {
					t.Fatalf("delete pipeline: %v", err)
				}
			}
			if want := []string{http.MethodPost, http.MethodGet, http.MethodPut, http.MethodDelete}; !reflect.DeepEqual(calls, want) {
				t.Errorf("calls = %v, want %v", calls, want)
			}
		})
	}
}

func TestScopedInputSetCRUD(t *testing.T) {
	for _, scope := range []string{"account", "org"} {
		t.Run(scope, func(t *testing.T) {
			basePath := "/v1/input-sets"
			if scope == "org" {
				basePath = "/v1/orgs/example_org/input-sets"
			}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				path := basePath
				if r.Method != http.MethodPost {
					path += "/input"
				}
				checkScopedPipelineRequest(t, r, r.Method, path)
				if got := r.URL.Query().Get("pipeline"); got != "pipe" {
					t.Errorf("pipeline query = %q, want pipe", got)
				}
				if r.Method == http.MethodPost || r.Method == http.MethodPut {
					var requestBody map[string]interface{}
					if err := json.NewDecoder(r.Body).Decode(&requestBody); err != nil {
						t.Errorf("decode input set body: %v", err)
					}
					if requestBody["version"] != "1" {
						t.Errorf("input set version = %v, want 1", requestBody["version"])
					}
				}
				switch r.Method {
				case http.MethodPost:
					writeScopedPipelineResponse(t, w, http.StatusCreated, `{"identifier":"input"}`)
				case http.MethodGet:
					writeScopedPipelineResponse(t, w, http.StatusOK, `{"identifier":"input","input_set_yaml":"inputSet: {}"}`)
				case http.MethodPut:
					writeScopedPipelineResponse(t, w, http.StatusOK, `{"identifier":"input"}`)
				case http.MethodDelete:
					writeScopedPipelineResponse(t, w, http.StatusNoContent, "")
				}
			}))
			defer server.Close()
			client, ctx := newScopedPipelineTestClient(server)
			createBody := InputSetCreateRequestBody{Identifier: "input", Name: "input", InputSetYaml: "inputSet: {}", Version: "1"}
			updateBody := InputSetUpdateRequestBody{Identifier: "input", Name: "updated", InputSetYaml: "inputSet: {}", Version: "1"}

			if scope == "account" {
				if _, _, err := client.AccountInputSetsApi.CreateInputSetAccount(ctx, createBody, "pipe", &AccountInputSetsApiCreateInputSetAccountOpts{HarnessAccount: optional.NewString("example_account")}); err != nil {
					t.Fatalf("create input set: %v", err)
				}
				if _, _, err := client.AccountInputSetsApi.GetInputSetAccount(ctx, "input", "pipe", &AccountInputSetsApiGetInputSetAccountOpts{HarnessAccount: optional.NewString("example_account")}); err != nil {
					t.Fatalf("get input set: %v", err)
				}
				if _, _, err := client.AccountInputSetsApi.UpdateInputSetAccount(ctx, updateBody, "pipe", "input", &AccountInputSetsApiUpdateInputSetAccountOpts{HarnessAccount: optional.NewString("example_account")}); err != nil {
					t.Fatalf("update input set: %v", err)
				}
				if _, err := client.AccountInputSetsApi.DeleteInputSetAccount(ctx, "input", "pipe", &AccountInputSetsApiDeleteInputSetAccountOpts{HarnessAccount: optional.NewString("example_account")}); err != nil {
					t.Fatalf("delete input set: %v", err)
				}
			} else {
				if _, _, err := client.OrgInputSetsApi.CreateInputSetOrg(ctx, createBody, "pipe", "example_org", &OrgInputSetsApiCreateInputSetOrgOpts{HarnessAccount: optional.NewString("example_account")}); err != nil {
					t.Fatalf("create input set: %v", err)
				}
				if _, _, err := client.OrgInputSetsApi.GetInputSetOrg(ctx, "example_org", "input", "pipe", &OrgInputSetsApiGetInputSetOrgOpts{HarnessAccount: optional.NewString("example_account")}); err != nil {
					t.Fatalf("get input set: %v", err)
				}
				if _, _, err := client.OrgInputSetsApi.UpdateInputSetOrg(ctx, updateBody, "pipe", "example_org", "input", &OrgInputSetsApiUpdateInputSetOrgOpts{HarnessAccount: optional.NewString("example_account")}); err != nil {
					t.Fatalf("update input set: %v", err)
				}
				if _, err := client.OrgInputSetsApi.DeleteInputSetOrg(ctx, "example_org", "input", "pipe", &OrgInputSetsApiDeleteInputSetOrgOpts{HarnessAccount: optional.NewString("example_account")}); err != nil {
					t.Fatalf("delete input set: %v", err)
				}
			}
		})
	}
}

func TestScopedTriggerCRUD(t *testing.T) {
	for _, scope := range []string{"account", "org"} {
		t.Run(scope, func(t *testing.T) {
			basePath := "/v1/pipelines/pipe/triggers"
			if scope == "org" {
				basePath = "/v1/orgs/example_org/pipelines/pipe/triggers"
			}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				path := basePath
				if r.Method != http.MethodPost {
					path += "/trigger"
				}
				checkScopedPipelineRequest(t, r, r.Method, path)
				if r.Method == http.MethodPost || r.Method == http.MethodPut {
					if got := r.URL.Query().Get("ignoreError"); got != "true" {
						t.Errorf("ignoreError query = %q, want true", got)
					}
				}
				switch r.Method {
				case http.MethodPost:
					writeScopedPipelineResponse(t, w, http.StatusCreated, `{"identifier":"trigger"}`)
				case http.MethodGet:
					writeScopedPipelineResponse(t, w, http.StatusOK, `{"identifier":"trigger","name":"trigger"}`)
				case http.MethodPut:
					writeScopedPipelineResponse(t, w, http.StatusOK, `{"identifier":"trigger"}`)
				case http.MethodDelete:
					writeScopedPipelineResponse(t, w, http.StatusNoContent, "")
				}
			}))
			defer server.Close()
			client, ctx := newScopedPipelineTestClient(server)
			createBody := TriggerCreateRequestBody{Identifier: "trigger", Name: "trigger", Yaml: "trigger: {}"}
			updateBody := TriggerUpdateRequestBody{Identifier: "trigger", Name: "updated", Yaml: "trigger: {}"}

			if scope == "account" {
				createOpts := &AccountTriggersApiCreateTriggerAccountOpts{HarnessAccount: optional.NewString("example_account"), IgnoreError: optional.NewBool(true)}
				if _, _, err := client.AccountTriggersApi.CreateTriggerAccount(ctx, createBody, "pipe", createOpts); err != nil {
					t.Fatalf("create trigger: %v", err)
				}
				if _, _, err := client.AccountTriggersApi.GetTriggerAccount(ctx, "pipe", "trigger", &AccountTriggersApiGetTriggerAccountOpts{HarnessAccount: optional.NewString("example_account")}); err != nil {
					t.Fatalf("get trigger: %v", err)
				}
				updateOpts := &AccountTriggersApiUpdateTriggerAccountOpts{HarnessAccount: optional.NewString("example_account"), IgnoreError: optional.NewBool(true)}
				if _, _, err := client.AccountTriggersApi.UpdateTriggerAccount(ctx, updateBody, "pipe", "trigger", updateOpts); err != nil {
					t.Fatalf("update trigger: %v", err)
				}
				if _, err := client.AccountTriggersApi.DeleteTriggerAccount(ctx, "pipe", "trigger", &AccountTriggersApiDeleteTriggerAccountOpts{HarnessAccount: optional.NewString("example_account")}); err != nil {
					t.Fatalf("delete trigger: %v", err)
				}
			} else {
				createOpts := &OrgTriggersApiCreateTriggerOrgOpts{HarnessAccount: optional.NewString("example_account"), IgnoreError: optional.NewBool(true)}
				if _, _, err := client.OrgTriggersApi.CreateTriggerOrg(ctx, createBody, "example_org", "pipe", createOpts); err != nil {
					t.Fatalf("create trigger: %v", err)
				}
				if _, _, err := client.OrgTriggersApi.GetTriggerOrg(ctx, "example_org", "pipe", "trigger", &OrgTriggersApiGetTriggerOrgOpts{HarnessAccount: optional.NewString("example_account")}); err != nil {
					t.Fatalf("get trigger: %v", err)
				}
				updateOpts := &OrgTriggersApiUpdateTriggerOrgOpts{HarnessAccount: optional.NewString("example_account"), IgnoreError: optional.NewBool(true)}
				if _, _, err := client.OrgTriggersApi.UpdateTriggerOrg(ctx, updateBody, "example_org", "pipe", "trigger", updateOpts); err != nil {
					t.Fatalf("update trigger: %v", err)
				}
				if _, err := client.OrgTriggersApi.DeleteTriggerOrg(ctx, "example_org", "pipe", "trigger", &OrgTriggersApiDeleteTriggerOrgOpts{HarnessAccount: optional.NewString("example_account")}); err != nil {
					t.Fatalf("delete trigger: %v", err)
				}
			}
		})
	}
}

func TestScopedPipelineExecution(t *testing.T) {
	for _, scope := range []string{"account", "org"} {
		t.Run(scope, func(t *testing.T) {
			path := "/v1/pipelines/pipe/execute"
			if scope == "org" {
				path = "/v1/orgs/example_org/pipelines/pipe/execute"
			}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				checkScopedPipelineRequest(t, r, http.MethodPost, path)
				query := r.URL.Query()
				if query.Get("module") != "cd" || query.Get("branch_name") != "main" {
					t.Errorf("execution query = %v", query)
				}
				if got := query["input_set_identifiers"]; !reflect.DeepEqual(got, []string{"base", "override"}) {
					t.Errorf("input_set_identifiers = %v", got)
				}
				var body PipelineExecuteRequestBody
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Errorf("decode execution body: %v", err)
				}
				if body.InputsYaml != "inputs: {}" {
					t.Errorf("execution body = %#v", body)
				}
				writeScopedPipelineResponse(t, w, http.StatusOK, `{"execution_details":{"execution_id":"exec","status":"Running"}}`)
			}))
			defer server.Close()
			client, ctx := newScopedPipelineTestClient(server)
			body := PipelineExecuteRequestBody{InputsYaml: "inputs: {}"}

			if scope == "account" {
				opts := &AccountPipelineExecutionApiExecuteAccountPipelineOpts{
					Body: optional.NewInterface(body), HarnessAccount: optional.NewString("example_account"), Module: optional.NewString("cd"),
					BranchName: optional.NewString("main"), InputSetIdentifiers: optional.NewInterface([]string{"base", "override"}),
				}
				resp, _, err := client.AccountPipelineExecutionApi.ExecuteAccountPipeline(ctx, "pipe", opts)
				if err != nil {
					t.Fatalf("execute pipeline: %v", err)
				}
				if resp.ExecutionDetails == nil || resp.ExecutionDetails.ExecutionId != "exec" || resp.ExecutionDetails.Status != "Running" {
					t.Errorf("execution response = %#v", resp)
				}
			} else {
				opts := &OrgPipelineExecutionApiExecuteOrgPipelineOpts{
					Body: optional.NewInterface(body), HarnessAccount: optional.NewString("example_account"), Module: optional.NewString("cd"),
					BranchName: optional.NewString("main"), InputSetIdentifiers: optional.NewInterface([]string{"base", "override"}),
				}
				resp, _, err := client.OrgPipelineExecutionApi.ExecuteOrgPipeline(ctx, "example_org", "pipe", opts)
				if err != nil {
					t.Fatalf("execute pipeline: %v", err)
				}
				if resp.ExecutionDetails == nil || resp.ExecutionDetails.ExecutionId != "exec" || resp.ExecutionDetails.Status != "Running" {
					t.Errorf("execution response = %#v", resp)
				}
			}
		})
	}
}

func TestScopedPipelineGetReturnsAPIError(t *testing.T) {
	for _, scope := range []string{"account", "org"} {
		t.Run(scope, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				writeScopedPipelineResponse(t, w, http.StatusNotFound, `{"message":"missing"}`)
			}))
			defer server.Close()
			client, ctx := newScopedPipelineTestClient(server)

			var httpResp *http.Response
			var err error
			if scope == "account" {
				_, httpResp, err = client.AccountPipelinesApi.GetPipelineAcc(ctx, "missing", &AccountPipelinesApiGetPipelineAccOpts{HarnessAccount: optional.NewString("example_account")})
			} else {
				_, httpResp, err = client.OrgPipelinesApi.GetPipelineOrg(ctx, "example_org", "missing", &OrgPipelinesApiGetPipelineOrgOpts{HarnessAccount: optional.NewString("example_account")})
			}
			if err == nil {
				t.Fatal("get pipeline error = nil, want API error")
			}
			if httpResp == nil || httpResp.StatusCode != http.StatusNotFound {
				t.Errorf("HTTP response = %#v, want 404", httpResp)
			}
		})
	}
}
