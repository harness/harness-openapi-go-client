# {{classname}}

All URIs are relative to *http://app.harness.io*

Method | HTTP request | Description
------------- | ------------- | -------------
[**ExecuteAccountPipeline**](AccountPipelineExecutionApi.md#ExecuteAccountPipeline) | **Post** /v1/pipelines/{pipeline}/execute | Execute Pipeline
[**ExecuteAccountStagesWithInputYaml**](AccountPipelineExecutionApi.md#ExecuteAccountStagesWithInputYaml) | **Post** /v1/pipelines/{pipeline}/execute/stages | Execute given Stages of a Pipeline
[**GetAccountLatestExecutionId**](AccountPipelineExecutionApi.md#GetAccountLatestExecutionId) | **Get** /v1/pipelines/{pipeline}/execute/latest-execution-id/{execution-id} | Latest ExecutionId from Retry Executions
[**GetAccountRetryHistory**](AccountPipelineExecutionApi.md#GetAccountRetryHistory) | **Get** /v1/pipelines/{pipeline}/execute/{execution-id}/retry-history | Get Retry History for a Pipeline Execution
[**GetAccountRetryStages**](AccountPipelineExecutionApi.md#GetAccountRetryStages) | **Get** /v1/pipelines/{pipeline}/execute/{execution-id}/retry-stages | Get retry stages for failed pipeline
[**GetAccountStagesExecutionList**](AccountPipelineExecutionApi.md#GetAccountStagesExecutionList) | **Get** /v1/pipelines/{pipeline}/execute/stages-execution-list | Get Stages execution List for a given Pipeline execution.
[**ListAccountNotificationRulesWithUnresolvedInputs**](AccountPipelineExecutionApi.md#ListAccountNotificationRulesWithUnresolvedInputs) | **Post** /v1/pipelines/{pipeline}/execute/notification-rules/unresolved-inputs | Reconcile the list of notification rules which needs to be provided value of input variables
[**RerunAccountPipeline**](AccountPipelineExecutionApi.md#RerunAccountPipeline) | **Post** /v1/pipelines/{pipeline}/execute/rerun/{execution-id} | Rerun Pipeline
[**RerunAccountStagesExecutionOfPipeline**](AccountPipelineExecutionApi.md#RerunAccountStagesExecutionOfPipeline) | **Post** /v1/pipelines/{pipeline}/execute/rerun/{execution-id}/stages | Re-run Stages Execution of a Pipeline
[**RetryAccountPipelineWithInputsetPipelineYaml**](AccountPipelineExecutionApi.md#RetryAccountPipelineWithInputsetPipelineYaml) | **Post** /v1/pipelines/{pipeline}/execute/retry/{execution-id} | Retry Pipeline
[**RunAccountDirectExecutionWithInputYaml**](AccountPipelineExecutionApi.md#RunAccountDirectExecutionWithInputYaml) | **Post** /v1/pipelines/{pipeline}/execute/direct | Executes a pipeline YAML directly with given input yaml
[**RunAccountDynamicExecutionWithInputYaml**](AccountPipelineExecutionApi.md#RunAccountDynamicExecutionWithInputYaml) | **Post** /v1/pipelines/{pipeline}/execute/dynamic | Execute Pipeline with dynamic Input YAML
[**RunAccountDynamicExecutionWithInputYamlInternal**](AccountPipelineExecutionApi.md#RunAccountDynamicExecutionWithInputYamlInternal) | **Post** /v1/pipelines/{pipeline}/execute/dynamic/internal | Execute Pipeline with dynamic Input YAML (Internal API)
[**ValidateAccountNotificationRulesWithUnresolvedInputs**](AccountPipelineExecutionApi.md#ValidateAccountNotificationRulesWithUnresolvedInputs) | **Post** /v1/pipelines/{pipeline}/execute/notification-rules/validate | Validates the pipeline level notification rules

# **ExecuteAccountPipeline**
> PipelineExecuteResponseBody ExecuteAccountPipeline(ctx, pipeline, optional)
Execute Pipeline

Pipeline Execution API

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **pipeline** | **string**| Pipeline identifier | 
 **optional** | ***AccountPipelineExecutionApiExecuteAccountPipelineOpts** | optional parameters | nil if no parameters

### Optional Parameters
Optional parameters are passed through a pointer to a AccountPipelineExecutionApiExecuteAccountPipelineOpts struct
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

# **ExecuteAccountStagesWithInputYaml**
> PipelineExecuteResponseBody ExecuteAccountStagesWithInputYaml(ctx, pipeline, optional)
Execute given Stages of a Pipeline

Execute given Stages of a Pipeline with Inputs

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **pipeline** | **string**| Pipeline identifier | 
 **optional** | ***AccountPipelineExecutionApiExecuteAccountStagesWithInputYamlOpts** | optional parameters | nil if no parameters

### Optional Parameters
Optional parameters are passed through a pointer to a AccountPipelineExecutionApiExecuteAccountStagesWithInputYamlOpts struct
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

# **GetAccountLatestExecutionId**
> RetryLatestExecutionResponseDto GetAccountLatestExecutionId(ctx, pipeline, executionId, optional)
Latest ExecutionId from Retry Executions

Returns execution id of the latest execution from all retries

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **pipeline** | **string**| Pipeline identifier | 
  **executionId** | **string**| Pipeline Execution identifier | 
 **optional** | ***AccountPipelineExecutionApiGetAccountLatestExecutionIdOpts** | optional parameters | nil if no parameters

### Optional Parameters
Optional parameters are passed through a pointer to a AccountPipelineExecutionApiGetAccountLatestExecutionIdOpts struct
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

# **GetAccountRetryHistory**
> RetryHistoryResponseDto GetAccountRetryHistory(ctx, pipeline, executionId, optional)
Get Retry History for a Pipeline Execution

Returns the retry history for a given pipeline execution.

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **pipeline** | **string**| Pipeline identifier | 
  **executionId** | **string**| Pipeline Execution identifier | 
 **optional** | ***AccountPipelineExecutionApiGetAccountRetryHistoryOpts** | optional parameters | nil if no parameters

### Optional Parameters
Optional parameters are passed through a pointer to a AccountPipelineExecutionApiGetAccountRetryHistoryOpts struct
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

# **GetAccountRetryStages**
> RetryInfo GetAccountRetryStages(ctx, pipeline, executionId, optional)
Get retry stages for failed pipeline

Get retry stages for failed pipeline

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **pipeline** | **string**| Pipeline identifier | 
  **executionId** | **string**| Pipeline Execution identifier | 
 **optional** | ***AccountPipelineExecutionApiGetAccountRetryStagesOpts** | optional parameters | nil if no parameters

### Optional Parameters
Optional parameters are passed through a pointer to a AccountPipelineExecutionApiGetAccountRetryStagesOpts struct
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

# **GetAccountStagesExecutionList**
> []StageExecutionResponseBody GetAccountStagesExecutionList(ctx, pipeline, optional)
Get Stages execution List for a given Pipeline execution.

Returns list of Stage identifiers with their names and stage dependencies

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **pipeline** | **string**| Pipeline identifier | 
 **optional** | ***AccountPipelineExecutionApiGetAccountStagesExecutionListOpts** | optional parameters | nil if no parameters

### Optional Parameters
Optional parameters are passed through a pointer to a AccountPipelineExecutionApiGetAccountStagesExecutionListOpts struct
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

# **ListAccountNotificationRulesWithUnresolvedInputs**
> UnresolvedNotificationRulesResponseBody ListAccountNotificationRulesWithUnresolvedInputs(ctx, body, pipeline, optional)
Reconcile the list of notification rules which needs to be provided value of input variables

API for retrieving notification rules with unresolved input variables

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **body** | [**NotificationTemplateReconcileRequestBody**](NotificationTemplateReconcileRequestBody.md)|  | 
  **pipeline** | **string**| Pipeline identifier | 
 **optional** | ***AccountPipelineExecutionApiListAccountNotificationRulesWithUnresolvedInputsOpts** | optional parameters | nil if no parameters

### Optional Parameters
Optional parameters are passed through a pointer to a AccountPipelineExecutionApiListAccountNotificationRulesWithUnresolvedInputsOpts struct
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

# **RerunAccountPipeline**
> PipelineExecuteResponseBody RerunAccountPipeline(ctx, pipeline, executionId, optional)
Rerun Pipeline

Rerun Pipeline Execution

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **pipeline** | **string**| Pipeline identifier | 
  **executionId** | **string**| Pipeline Execution identifier | 
 **optional** | ***AccountPipelineExecutionApiRerunAccountPipelineOpts** | optional parameters | nil if no parameters

### Optional Parameters
Optional parameters are passed through a pointer to a AccountPipelineExecutionApiRerunAccountPipelineOpts struct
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

# **RerunAccountStagesExecutionOfPipeline**
> PipelineExecuteResponseBody RerunAccountStagesExecutionOfPipeline(ctx, pipeline, executionId, optional)
Re-run Stages Execution of a Pipeline

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **pipeline** | **string**| Pipeline identifier | 
  **executionId** | **string**| Pipeline Execution identifier | 
 **optional** | ***AccountPipelineExecutionApiRerunAccountStagesExecutionOfPipelineOpts** | optional parameters | nil if no parameters

### Optional Parameters
Optional parameters are passed through a pointer to a AccountPipelineExecutionApiRerunAccountStagesExecutionOfPipelineOpts struct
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

# **RetryAccountPipelineWithInputsetPipelineYaml**
> PipelineExecuteResponseBody RetryAccountPipelineWithInputsetPipelineYaml(ctx, pipeline, executionId, optional)
Retry Pipeline

Retry a executed Pipeline with inputSet Pipeline yaml.

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **pipeline** | **string**| Pipeline identifier | 
  **executionId** | **string**| Pipeline Execution identifier | 
 **optional** | ***AccountPipelineExecutionApiRetryAccountPipelineWithInputsetPipelineYamlOpts** | optional parameters | nil if no parameters

### Optional Parameters
Optional parameters are passed through a pointer to a AccountPipelineExecutionApiRetryAccountPipelineWithInputsetPipelineYamlOpts struct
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

# **RunAccountDirectExecutionWithInputYaml**
> PipelineExecuteResponseBody RunAccountDirectExecutionWithInputYaml(ctx, pipeline, optional)
Executes a pipeline YAML directly with given input yaml

API for executing a dynamic pipeline input YAML.

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **pipeline** | **string**| Pipeline identifier | 
 **optional** | ***AccountPipelineExecutionApiRunAccountDirectExecutionWithInputYamlOpts** | optional parameters | nil if no parameters

### Optional Parameters
Optional parameters are passed through a pointer to a AccountPipelineExecutionApiRunAccountDirectExecutionWithInputYamlOpts struct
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

# **RunAccountDynamicExecutionWithInputYaml**
> PipelineExecuteResponseBody RunAccountDynamicExecutionWithInputYaml(ctx, pipeline, optional)
Execute Pipeline with dynamic Input YAML

API for executing a dynamic pipeline input YAML.

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **pipeline** | **string**| Pipeline identifier | 
 **optional** | ***AccountPipelineExecutionApiRunAccountDynamicExecutionWithInputYamlOpts** | optional parameters | nil if no parameters

### Optional Parameters
Optional parameters are passed through a pointer to a AccountPipelineExecutionApiRunAccountDynamicExecutionWithInputYamlOpts struct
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

# **RunAccountDynamicExecutionWithInputYamlInternal**
> PipelineExecuteResponseBody RunAccountDynamicExecutionWithInputYamlInternal(ctx, pipeline, optional)
Execute Pipeline with dynamic Input YAML (Internal API)

Internal API for executing a dynamic pipeline input YAML.

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **pipeline** | **string**| Pipeline identifier | 
 **optional** | ***AccountPipelineExecutionApiRunAccountDynamicExecutionWithInputYamlInternalOpts** | optional parameters | nil if no parameters

### Optional Parameters
Optional parameters are passed through a pointer to a AccountPipelineExecutionApiRunAccountDynamicExecutionWithInputYamlInternalOpts struct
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

# **ValidateAccountNotificationRulesWithUnresolvedInputs**
> PipelineNotificationTemplateValidateResponseBody ValidateAccountNotificationRulesWithUnresolvedInputs(ctx, body, pipeline, optional)
Validates the pipeline level notification rules

API for validating notification rules with unresolved input variables

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **body** | [**NotificationTemplateReconcileRequestBody**](NotificationTemplateReconcileRequestBody.md)|  | 
  **pipeline** | **string**| Pipeline identifier | 
 **optional** | ***AccountPipelineExecutionApiValidateAccountNotificationRulesWithUnresolvedInputsOpts** | optional parameters | nil if no parameters

### Optional Parameters
Optional parameters are passed through a pointer to a AccountPipelineExecutionApiValidateAccountNotificationRulesWithUnresolvedInputsOpts struct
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

