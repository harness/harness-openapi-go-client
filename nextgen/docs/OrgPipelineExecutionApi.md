# {{classname}}

All URIs are relative to *http://app.harness.io*

Method | HTTP request | Description
------------- | ------------- | -------------
[**ExecuteOrgPipeline**](OrgPipelineExecutionApi.md#ExecuteOrgPipeline) | **Post** /v1/orgs/{org}/pipelines/{pipeline}/execute | Execute Pipeline
[**ExecuteOrgStagesWithInputYaml**](OrgPipelineExecutionApi.md#ExecuteOrgStagesWithInputYaml) | **Post** /v1/orgs/{org}/pipelines/{pipeline}/execute/stages | Execute given Stages of a Pipeline
[**GetOrgLatestExecutionId**](OrgPipelineExecutionApi.md#GetOrgLatestExecutionId) | **Get** /v1/orgs/{org}/pipelines/{pipeline}/execute/latest-execution-id/{execution-id} | Latest ExecutionId from Retry Executions
[**GetOrgRetryHistory**](OrgPipelineExecutionApi.md#GetOrgRetryHistory) | **Get** /v1/orgs/{org}/pipelines/{pipeline}/execute/{execution-id}/retry-history | Get Retry History for a Pipeline Execution
[**GetOrgRetryStages**](OrgPipelineExecutionApi.md#GetOrgRetryStages) | **Get** /v1/orgs/{org}/pipelines/{pipeline}/execute/{execution-id}/retry-stages | Get retry stages for failed pipeline
[**GetOrgStagesExecutionList**](OrgPipelineExecutionApi.md#GetOrgStagesExecutionList) | **Get** /v1/orgs/{org}/pipelines/{pipeline}/execute/stages-execution-list | Get Stages execution List for a given Pipeline execution.
[**ListOrgNotificationRulesWithUnresolvedInputs**](OrgPipelineExecutionApi.md#ListOrgNotificationRulesWithUnresolvedInputs) | **Post** /v1/orgs/{org}/pipelines/{pipeline}/execute/notification-rules/unresolved-inputs | Reconcile the list of notification rules which needs to be provided value of input variables
[**RerunOrgPipeline**](OrgPipelineExecutionApi.md#RerunOrgPipeline) | **Post** /v1/orgs/{org}/pipelines/{pipeline}/execute/rerun/{execution-id} | Rerun Pipeline
[**RerunOrgStagesExecutionOfPipeline**](OrgPipelineExecutionApi.md#RerunOrgStagesExecutionOfPipeline) | **Post** /v1/orgs/{org}/pipelines/{pipeline}/execute/rerun/{execution-id}/stages | Re-run Stages Execution of a Pipeline
[**RetryOrgPipelineWithInputsetPipelineYaml**](OrgPipelineExecutionApi.md#RetryOrgPipelineWithInputsetPipelineYaml) | **Post** /v1/orgs/{org}/pipelines/{pipeline}/execute/retry/{execution-id} | Retry Pipeline
[**RunOrgDirectExecutionWithInputYaml**](OrgPipelineExecutionApi.md#RunOrgDirectExecutionWithInputYaml) | **Post** /v1/orgs/{org}/pipelines/{pipeline}/execute/direct | Executes a pipeline YAML directly with given input yaml
[**RunOrgDynamicExecutionWithInputYaml**](OrgPipelineExecutionApi.md#RunOrgDynamicExecutionWithInputYaml) | **Post** /v1/orgs/{org}/pipelines/{pipeline}/execute/dynamic | Execute Pipeline with dynamic Input YAML
[**RunOrgDynamicExecutionWithInputYamlInternal**](OrgPipelineExecutionApi.md#RunOrgDynamicExecutionWithInputYamlInternal) | **Post** /v1/orgs/{org}/pipelines/{pipeline}/execute/dynamic/internal | Execute Pipeline with dynamic Input YAML (Internal API)
[**ValidateOrgNotificationRulesWithUnresolvedInputs**](OrgPipelineExecutionApi.md#ValidateOrgNotificationRulesWithUnresolvedInputs) | **Post** /v1/orgs/{org}/pipelines/{pipeline}/execute/notification-rules/validate | Validates the pipeline level notification rules

# **ExecuteOrgPipeline**
> PipelineExecuteResponseBody ExecuteOrgPipeline(ctx, org, pipeline, optional)
Execute Pipeline

Pipeline Execution API

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **org** | **string**| Organization identifier | 
  **pipeline** | **string**| Pipeline identifier | 
 **optional** | ***OrgPipelineExecutionApiExecuteOrgPipelineOpts** | optional parameters | nil if no parameters

### Optional Parameters
Optional parameters are passed through a pointer to a OrgPipelineExecutionApiExecuteOrgPipelineOpts struct
Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **body** | [**optional.Interface of PipelineExecuteRequestBody**](PipelineExecuteRequestBody.md)|  | 
 **module** | **optional.**| Module type for the entity. If its from deployments,type will be CD , if its from build type will be CI | 
 **useFqnIfErrorResponse** | **optional.**| Use FQN in error response. | [default to false]
 **notifyOnlyUser** | **optional.**|  | [default to false]
 **notes** | **optional.**| Notes of a pipeline execution | 
 **harnessAccount** | **optional.**| Slug field of the account the resource is scoped to. This is required for Authorization methods other than the x-api-key header. If you are using the x-api-key header, this can be skipped. | 
 **branchName** | **optional.**| Name of the branch (for Git Experience). | 
 **connectorRef** | **optional.**| Identifier of the Harness Connector used for CRUD operations on the Entity (for Git Experience). | 
 **repoName** | **optional.**| Name of the repository (for Git Experience). | 
 **inputSetIdentifiers** | [**optional.Interface of []string**](string.md)| Input set identifiers for tracking and filtering pipeline executions. A list of input set identifiers to apply. | 

### Return type

[**PipelineExecuteResponseBody**](PipelineExecuteResponseBody.md)

### Authorization

[x-api-key](../README.md#x-api-key)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **ExecuteOrgStagesWithInputYaml**
> PipelineExecuteResponseBody ExecuteOrgStagesWithInputYaml(ctx, org, pipeline, optional)
Execute given Stages of a Pipeline

Execute given Stages of a Pipeline with Inputs

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **org** | **string**| Organization identifier | 
  **pipeline** | **string**| Pipeline identifier | 
 **optional** | ***OrgPipelineExecutionApiExecuteOrgStagesWithInputYamlOpts** | optional parameters | nil if no parameters

### Optional Parameters
Optional parameters are passed through a pointer to a OrgPipelineExecutionApiExecuteOrgStagesWithInputYamlOpts struct
Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **body** | [**optional.Interface of RunStageRequestBody**](RunStageRequestBody.md)|  | 
 **harnessAccount** | **optional.**| Slug field of the account the resource is scoped to. This is required for Authorization methods other than the x-api-key header. If you are using the x-api-key header, this can be skipped. | 
 **module** | **optional.**| Module type for the entity. If its from deployments,type will be CD , if its from build type will be CI. | 
 **useFqnIfError** | **optional.**| Use FQN in error response. | [default to false]
 **notes** | **optional.**| Notes of a Pipeline execution. | 
 **branchName** | **optional.**| Name of the branch (for Git Experience). | 
 **connectorRef** | **optional.**| Identifier of the Harness Connector used for CRUD operations on the Entity (for Git Experience). | 
 **repoName** | **optional.**| Name of the repository (for Git Experience). | 
 **inputSetIdentifiers** | [**optional.Interface of []string**](string.md)| Input set identifiers for tracking and filtering pipeline executions. A list of input set identifiers to apply. | 

### Return type

[**PipelineExecuteResponseBody**](PipelineExecuteResponseBody.md)

### Authorization

[x-api-key](../README.md#x-api-key)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **GetOrgLatestExecutionId**
> RetryLatestExecutionResponseDto GetOrgLatestExecutionId(ctx, org, pipeline, executionId, optional)
Latest ExecutionId from Retry Executions

Returns execution id of the latest execution from all retries

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **org** | **string**| Organization identifier | 
  **pipeline** | **string**| Pipeline identifier | 
  **executionId** | **string**| Pipeline Execution identifier | 
 **optional** | ***OrgPipelineExecutionApiGetOrgLatestExecutionIdOpts** | optional parameters | nil if no parameters

### Optional Parameters
Optional parameters are passed through a pointer to a OrgPipelineExecutionApiGetOrgLatestExecutionIdOpts struct
Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **harnessAccount** | **optional.String**| Slug field of the account the resource is scoped to. This is required for Authorization methods other than the x-api-key header. If you are using the x-api-key header, this can be skipped. | 

### Return type

[**RetryLatestExecutionResponseDto**](RetryLatestExecutionResponseDto.md)

### Authorization

[x-api-key](../README.md#x-api-key)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **GetOrgRetryHistory**
> RetryHistoryResponseDto GetOrgRetryHistory(ctx, org, pipeline, executionId, optional)
Get Retry History for a Pipeline Execution

Returns the retry history for a given pipeline execution.

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **org** | **string**| Organization identifier | 
  **pipeline** | **string**| Pipeline identifier | 
  **executionId** | **string**| Pipeline Execution identifier | 
 **optional** | ***OrgPipelineExecutionApiGetOrgRetryHistoryOpts** | optional parameters | nil if no parameters

### Optional Parameters
Optional parameters are passed through a pointer to a OrgPipelineExecutionApiGetOrgRetryHistoryOpts struct
Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **harnessAccount** | **optional.String**| Slug field of the account the resource is scoped to. This is required for Authorization methods other than the x-api-key header. If you are using the x-api-key header, this can be skipped. | 

### Return type

[**RetryHistoryResponseDto**](RetryHistoryResponseDto.md)

### Authorization

[x-api-key](../README.md#x-api-key)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **GetOrgRetryStages**
> RetryInfo GetOrgRetryStages(ctx, org, pipeline, executionId, optional)
Get retry stages for failed pipeline

Get retry stages for failed pipeline

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **org** | **string**| Organization identifier | 
  **pipeline** | **string**| Pipeline identifier | 
  **executionId** | **string**| Pipeline Execution identifier | 
 **optional** | ***OrgPipelineExecutionApiGetOrgRetryStagesOpts** | optional parameters | nil if no parameters

### Optional Parameters
Optional parameters are passed through a pointer to a OrgPipelineExecutionApiGetOrgRetryStagesOpts struct
Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **loadFromCache** | **optional.String**| Flag to enable loading the remote pipeline from git or git cache | [default to false]
 **harnessAccount** | **optional.String**| Slug field of the account the resource is scoped to. This is required for Authorization methods other than the x-api-key header. If you are using the x-api-key header, this can be skipped. | 

### Return type

[**RetryInfo**](RetryInfo.md)

### Authorization

[x-api-key](../README.md#x-api-key)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **GetOrgStagesExecutionList**
> []StageExecutionResponseBody GetOrgStagesExecutionList(ctx, org, pipeline, optional)
Get Stages execution List for a given Pipeline execution.

Returns list of Stage identifiers with their names and stage dependencies

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **org** | **string**| Organization identifier | 
  **pipeline** | **string**| Pipeline identifier | 
 **optional** | ***OrgPipelineExecutionApiGetOrgStagesExecutionListOpts** | optional parameters | nil if no parameters

### Optional Parameters
Optional parameters are passed through a pointer to a OrgPipelineExecutionApiGetOrgStagesExecutionListOpts struct
Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **harnessAccount** | **optional.String**| Slug field of the account the resource is scoped to. This is required for Authorization methods other than the x-api-key header. If you are using the x-api-key header, this can be skipped. | 
 **loadFromCache** | **optional.String**| Flag to enable loading the remote Pipeline from git or git cache | [default to false]
 **branchName** | **optional.String**| Name of the branch (for Git Experience). | 
 **connectorRef** | **optional.String**| Identifier of the Harness Connector used for CRUD operations on the Entity (for Git Experience). | 
 **repoName** | **optional.String**| Name of the repository (for Git Experience). | 

### Return type

[**[]StageExecutionResponseBody**](array.md)

### Authorization

[x-api-key](../README.md#x-api-key)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **ListOrgNotificationRulesWithUnresolvedInputs**
> UnresolvedNotificationRulesResponseBody ListOrgNotificationRulesWithUnresolvedInputs(ctx, body, org, pipeline, optional)
Reconcile the list of notification rules which needs to be provided value of input variables

API for retrieving notification rules with unresolved input variables

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **body** | [**NotificationTemplateReconcileRequestBody**](NotificationTemplateReconcileRequestBody.md)|  | 
  **org** | **string**| Organization identifier | 
  **pipeline** | **string**| Pipeline identifier | 
 **optional** | ***OrgPipelineExecutionApiListOrgNotificationRulesWithUnresolvedInputsOpts** | optional parameters | nil if no parameters

### Optional Parameters
Optional parameters are passed through a pointer to a OrgPipelineExecutionApiListOrgNotificationRulesWithUnresolvedInputsOpts struct
Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **harnessAccount** | **optional.**| Slug field of the account the resource is scoped to. This is required for Authorization methods other than the x-api-key header. If you are using the x-api-key header, this can be skipped. | 

### Return type

[**UnresolvedNotificationRulesResponseBody**](UnresolvedNotificationRulesResponseBody.md)

### Authorization

[x-api-key](../README.md#x-api-key)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **RerunOrgPipeline**
> PipelineExecuteResponseBody RerunOrgPipeline(ctx, org, pipeline, executionId, optional)
Rerun Pipeline

Rerun Pipeline Execution

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **org** | **string**| Organization identifier | 
  **pipeline** | **string**| Pipeline identifier | 
  **executionId** | **string**| Pipeline Execution identifier | 
 **optional** | ***OrgPipelineExecutionApiRerunOrgPipelineOpts** | optional parameters | nil if no parameters

### Optional Parameters
Optional parameters are passed through a pointer to a OrgPipelineExecutionApiRerunOrgPipelineOpts struct
Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **body** | [**optional.Interface of RerunPipelineRequest**](RerunPipelineRequest.md)|  | 
 **harnessAccount** | **optional.**| Slug field of the account the resource is scoped to. This is required for Authorization methods other than the x-api-key header. If you are using the x-api-key header, this can be skipped. | 
 **module** | **optional.**| Module type for the entity. If its from deployments,type will be CD , if its from build type will be CI. | 
 **useFqnIfError** | **optional.**|  | [default to false]
 **notes** | **optional.**| Notes of a pipeline execution | 
 **branchName** | **optional.**| Name of the branch (for Git Experience). | 
 **connectorRef** | **optional.**| Identifier of the Harness Connector used for CRUD operations on the Entity (for Git Experience). | 
 **repoName** | **optional.**| Name of the repository (for Git Experience). | 
 **useOriginalPipelineYaml** | **optional.**| Whether to use the original pipeline yaml from the original execution on rerun. | [default to false]

### Return type

[**PipelineExecuteResponseBody**](PipelineExecuteResponseBody.md)

### Authorization

[x-api-key](../README.md#x-api-key)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **RerunOrgStagesExecutionOfPipeline**
> PipelineExecuteResponseBody RerunOrgStagesExecutionOfPipeline(ctx, org, pipeline, executionId, optional)
Re-run Stages Execution of a Pipeline

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **org** | **string**| Organization identifier | 
  **pipeline** | **string**| Pipeline identifier | 
  **executionId** | **string**| Pipeline Execution identifier | 
 **optional** | ***OrgPipelineExecutionApiRerunOrgStagesExecutionOfPipelineOpts** | optional parameters | nil if no parameters

### Optional Parameters
Optional parameters are passed through a pointer to a OrgPipelineExecutionApiRerunOrgStagesExecutionOfPipelineOpts struct
Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **body** | [**optional.Interface of RunStageRequestBody**](RunStageRequestBody.md)|  | 
 **harnessAccount** | **optional.**| Slug field of the account the resource is scoped to. This is required for Authorization methods other than the x-api-key header. If you are using the x-api-key header, this can be skipped. | 
 **branchName** | **optional.**| Name of the branch (for Git Experience). | 
 **connectorRef** | **optional.**| Identifier of the Harness Connector used for CRUD operations on the Entity (for Git Experience). | 
 **repoName** | **optional.**| Name of the repository (for Git Experience) | 
 **useFqnIfError** | **optional.**| Use FQN in error response | [default to false]
 **module** | **optional.**| Module type for the entity. If its from deployments,type will be CD , if its from build type will be CI. | 
 **notes** | **optional.**| Notes of a pipeline execution | 

### Return type

[**PipelineExecuteResponseBody**](PipelineExecuteResponseBody.md)

### Authorization

[x-api-key](../README.md#x-api-key)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **RetryOrgPipelineWithInputsetPipelineYaml**
> PipelineExecuteResponseBody RetryOrgPipelineWithInputsetPipelineYaml(ctx, org, pipeline, executionId, optional)
Retry Pipeline

Retry a executed Pipeline with inputSet Pipeline yaml.

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **org** | **string**| Organization identifier | 
  **pipeline** | **string**| Pipeline identifier | 
  **executionId** | **string**| Pipeline Execution identifier | 
 **optional** | ***OrgPipelineExecutionApiRetryOrgPipelineWithInputsetPipelineYamlOpts** | optional parameters | nil if no parameters

### Optional Parameters
Optional parameters are passed through a pointer to a OrgPipelineExecutionApiRetryOrgPipelineWithInputsetPipelineYamlOpts struct
Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **body** | [**optional.Interface of RetryPipelineRequest**](RetryPipelineRequest.md)|  | 
 **harnessAccount** | **optional.**| Slug field of the account the resource is scoped to. This is required for Authorization methods other than the x-api-key header. If you are using the x-api-key header, this can be skipped. | 
 **module** | **optional.**| Module type for the entity. If its from deployments,type will be CD , if its from build type will be CI. | 
 **retryStages** | [**optional.Interface of []string**](string.md)| This param contains the identifier of stages from where to resume. It will be a list if we want to retry from parallel group. | 
 **runAllStages** | **optional.**| This param provides an option to run only the failed stages when Pipeline fails at parallel group. By default, it will run all the stages in the failed parallel group. | [default to true]
 **notes** | **optional.**| Notes of a Pipeline execution. | 

### Return type

[**PipelineExecuteResponseBody**](PipelineExecuteResponseBody.md)

### Authorization

[x-api-key](../README.md#x-api-key)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **RunOrgDirectExecutionWithInputYaml**
> PipelineExecuteResponseBody RunOrgDirectExecutionWithInputYaml(ctx, org, pipeline, optional)
Executes a pipeline YAML directly with given input yaml

API for executing a dynamic pipeline input YAML.

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **org** | **string**| Organization identifier | 
  **pipeline** | **string**| Pipeline identifier | 
 **optional** | ***OrgPipelineExecutionApiRunOrgDirectExecutionWithInputYamlOpts** | optional parameters | nil if no parameters

### Optional Parameters
Optional parameters are passed through a pointer to a OrgPipelineExecutionApiRunOrgDirectExecutionWithInputYamlOpts struct
Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **body** | [**optional.Interface of DirectPipelineExecuteRequestBody**](DirectPipelineExecuteRequestBody.md)|  | 
 **harnessAccount** | **optional.**| Slug field of the account the resource is scoped to. This is required for Authorization methods other than the x-api-key header. If you are using the x-api-key header, this can be skipped. | 
 **moduleType** | **optional.**| The module from which execution was triggered. | 
 **notes** | **optional.**| Notes of a pipeline execution | 
 **notifyOnlyUser** | **optional.**|  | [default to false]

### Return type

[**PipelineExecuteResponseBody**](PipelineExecuteResponseBody.md)

### Authorization

[x-api-key](../README.md#x-api-key)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **RunOrgDynamicExecutionWithInputYaml**
> PipelineExecuteResponseBody RunOrgDynamicExecutionWithInputYaml(ctx, org, pipeline, optional)
Execute Pipeline with dynamic Input YAML

API for executing a dynamic pipeline input YAML.

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **org** | **string**| Organization identifier | 
  **pipeline** | **string**| Pipeline identifier | 
 **optional** | ***OrgPipelineExecutionApiRunOrgDynamicExecutionWithInputYamlOpts** | optional parameters | nil if no parameters

### Optional Parameters
Optional parameters are passed through a pointer to a OrgPipelineExecutionApiRunOrgDynamicExecutionWithInputYamlOpts struct
Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **body** | [**optional.Interface of DynamicPipelineExecuteRequestBody**](DynamicPipelineExecuteRequestBody.md)|  | 
 **harnessAccount** | **optional.**| Slug field of the account the resource is scoped to. This is required for Authorization methods other than the x-api-key header. If you are using the x-api-key header, this can be skipped. | 
 **moduleType** | **optional.**| The module from which execution was triggered. | 
 **notes** | **optional.**| Notes of a pipeline execution | 
 **notifyOnlyUser** | **optional.**|  | [default to false]

### Return type

[**PipelineExecuteResponseBody**](PipelineExecuteResponseBody.md)

### Authorization

[x-api-key](../README.md#x-api-key)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **RunOrgDynamicExecutionWithInputYamlInternal**
> PipelineExecuteResponseBody RunOrgDynamicExecutionWithInputYamlInternal(ctx, org, pipeline, optional)
Execute Pipeline with dynamic Input YAML (Internal API)

Internal API for executing a dynamic pipeline input YAML.

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **org** | **string**| Organization identifier | 
  **pipeline** | **string**| Pipeline identifier | 
 **optional** | ***OrgPipelineExecutionApiRunOrgDynamicExecutionWithInputYamlInternalOpts** | optional parameters | nil if no parameters

### Optional Parameters
Optional parameters are passed through a pointer to a OrgPipelineExecutionApiRunOrgDynamicExecutionWithInputYamlInternalOpts struct
Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **body** | [**optional.Interface of DynamicPipelineExecuteInternalRequestBody**](DynamicPipelineExecuteInternalRequestBody.md)|  | 
 **harnessAccount** | **optional.**| Slug field of the account the resource is scoped to. This is required for Authorization methods other than the x-api-key header. If you are using the x-api-key header, this can be skipped. | 
 **moduleType** | **optional.**| The module from which execution was triggered. | 
 **notes** | **optional.**| Notes of a pipeline execution | 
 **notifyOnlyUser** | **optional.**|  | [default to false]

### Return type

[**PipelineExecuteResponseBody**](PipelineExecuteResponseBody.md)

### Authorization

[x-api-key](../README.md#x-api-key)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **ValidateOrgNotificationRulesWithUnresolvedInputs**
> PipelineNotificationTemplateValidateResponseBody ValidateOrgNotificationRulesWithUnresolvedInputs(ctx, body, org, pipeline, optional)
Validates the pipeline level notification rules

API for validating notification rules with unresolved input variables

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **body** | [**NotificationTemplateReconcileRequestBody**](NotificationTemplateReconcileRequestBody.md)|  | 
  **org** | **string**| Organization identifier | 
  **pipeline** | **string**| Pipeline identifier | 
 **optional** | ***OrgPipelineExecutionApiValidateOrgNotificationRulesWithUnresolvedInputsOpts** | optional parameters | nil if no parameters

### Optional Parameters
Optional parameters are passed through a pointer to a OrgPipelineExecutionApiValidateOrgNotificationRulesWithUnresolvedInputsOpts struct
Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **harnessAccount** | **optional.**| Slug field of the account the resource is scoped to. This is required for Authorization methods other than the x-api-key header. If you are using the x-api-key header, this can be skipped. | 

### Return type

[**PipelineNotificationTemplateValidateResponseBody**](PipelineNotificationTemplateValidateResponseBody.md)

### Authorization

[x-api-key](../README.md#x-api-key)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

