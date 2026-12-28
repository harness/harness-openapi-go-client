# {{classname}}

All URIs are relative to *http://app.harness.io*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CreatePipelineAcc**](AccountPipelinesApi.md#CreatePipelineAcc) | **Post** /v1/pipelines | Create a Pipeline
[**DeletePipelineAcc**](AccountPipelinesApi.md#DeletePipelineAcc) | **Delete** /v1/pipelines/{pipeline} | Delete a Pipeline
[**GetInputsSchemaDetailsAcc**](AccountPipelinesApi.md#GetInputsSchemaDetailsAcc) | **Get** /v1/pipelines/{pipeline}/inputs-schema | Get inputs schema details
[**GetPipelineAcc**](AccountPipelinesApi.md#GetPipelineAcc) | **Get** /v1/pipelines/{pipeline} | Retrieve a Pipeline
[**GetPipelineMoveStatus**](AccountPipelinesApi.md#GetPipelineMoveStatus) | **Get** /v1/pipelines/move-status/{move_id} | Get status of a pipeline move operation
[**GetPipelineValidateResultAcc**](AccountPipelinesApi.md#GetPipelineValidateResultAcc) | **Get** /v1/pipelines/validate/{uuid} | Get Pipeline Validation Result
[**GetStepFqnListAcc**](AccountPipelinesApi.md#GetStepFqnListAcc) | **Post** /v1/pipelines/step-fqn-list | Get Step FQN List
[**ImportPipelineFromGitAcc**](AccountPipelinesApi.md#ImportPipelineFromGitAcc) | **Post** /v1/pipelines/{pipeline}/import | Get Pipeline YAML from Git Repository
[**ListPipelinesAcc**](AccountPipelinesApi.md#ListPipelinesAcc) | **Get** /v1/pipelines | List Pipelines
[**MoveConfigAcc**](AccountPipelinesApi.md#MoveConfigAcc) | **Post** /v1/pipelines/{pipeline}/move-config | Move Pipeline YAML from inline to remote
[**PatchPipelineAcc**](AccountPipelinesApi.md#PatchPipelineAcc) | **Patch** /v1/pipelines/{pipeline} | Patch API for pipeline
[**StartPipelineValidationEventAcc**](AccountPipelinesApi.md#StartPipelineValidationEventAcc) | **Post** /v1/pipelines/{pipeline}/validate | Start a Pipeline Validation Event
[**UpdatePipelineAcc**](AccountPipelinesApi.md#UpdatePipelineAcc) | **Put** /v1/pipelines/{pipeline} | Update a Pipeline
[**UpdatePipelineGitMetadataAcc**](AccountPipelinesApi.md#UpdatePipelineGitMetadataAcc) | **Put** /v1/pipelines/{pipeline}/git-metadata | Update GitMetadata for Remote Pipelines

# **CreatePipelineAcc**
> PipelineCreateResponseBody CreatePipelineAcc(ctx, body, optional)
Create a Pipeline

Creates a Pipeline.

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **body** | [**PipelineCreateRequestBody**](PipelineCreateRequestBody.md)| Pipeline request body | 
 **optional** | ***AccountPipelinesApiCreatePipelineAccOpts** | optional parameters | nil if no parameters

### Optional Parameters
Optional parameters are passed through a pointer to a AccountPipelinesApiCreatePipelineAccOpts struct
Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **harnessAccount** | **optional.**| Slug field of the account the resource is scoped to. This is required for Authorization methods other than the x-api-key header. If you are using the x-api-key header, this can be skipped. | 
 **isPublic** | **optional.**| Defines whether pipeline is globally accessible. | [default to false]
 **enableDAG** | **optional.**| Enable DAG execution for pipeline. | [default to false]
 **type_** | **optional.**| Type of the entity: &#x60;pipeline&#x60; or &#x60;workflow&#x60;. Defaults to &#x60;pipeline&#x60;. Applies to V1 YAML only. | 

### Return type

[**PipelineCreateResponseBody**](PipelineCreateResponseBody.md)

### Authorization

[x-api-key](../README.md#x-api-key)

### HTTP request headers

 - **Content-Type**: application/json, application/yaml
 - **Accept**: application/json, application/yaml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **DeletePipelineAcc**
> DeletePipelineAcc(ctx, pipeline, optional)
Delete a Pipeline

Deletes a Pipeline.

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **pipeline** | **string**| Pipeline identifier | 
 **optional** | ***AccountPipelinesApiDeletePipelineAccOpts** | optional parameters | nil if no parameters

### Optional Parameters
Optional parameters are passed through a pointer to a AccountPipelinesApiDeletePipelineAccOpts struct
Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **harnessAccount** | **optional.String**| Slug field of the account the resource is scoped to. This is required for Authorization methods other than the x-api-key header. If you are using the x-api-key header, this can be skipped. | 

### Return type

 (empty response body)

### Authorization

[x-api-key](../README.md#x-api-key)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json, application/yaml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **GetInputsSchemaDetailsAcc**
> PipelineInputSchemaDetailsResponseBody GetInputsSchemaDetailsAcc(ctx, pipeline, optional)
Get inputs schema details

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **pipeline** | **string**| Pipeline identifier | 
 **optional** | ***AccountPipelinesApiGetInputsSchemaDetailsAccOpts** | optional parameters | nil if no parameters

### Optional Parameters
Optional parameters are passed through a pointer to a AccountPipelinesApiGetInputsSchemaDetailsAccOpts struct
Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **harnessAccount** | **optional.String**| Slug field of the account the resource is scoped to. This is required for Authorization methods other than the x-api-key header. If you are using the x-api-key header, this can be skipped. | 
 **branchName** | **optional.String**| Name of the branch (for Git Experience). | 
 **connectorRef** | **optional.String**| Identifier of the Harness Connector used for CRUD operations on the Entity (for Git Experience). | 
 **isHarnessCodeRepo** | **optional.Bool**| Is Git Experience repo harness code. | 
 **repoName** | **optional.String**| Name of the repository (for Git Experience). | 

### Return type

[**PipelineInputSchemaDetailsResponseBody**](PipelineInputSchemaDetailsResponseBody.md)

### Authorization

[x-api-key](../README.md#x-api-key)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **GetPipelineAcc**
> PipelineGetResponseBody GetPipelineAcc(ctx, pipeline, optional)
Retrieve a Pipeline

Retrieves a Pipeline.

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **pipeline** | **string**| Pipeline identifier | 
 **optional** | ***AccountPipelinesApiGetPipelineAccOpts** | optional parameters | nil if no parameters

### Optional Parameters
Optional parameters are passed through a pointer to a AccountPipelinesApiGetPipelineAccOpts struct
Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **harnessAccount** | **optional.String**| Slug field of the account the resource is scoped to. This is required for Authorization methods other than the x-api-key header. If you are using the x-api-key header, this can be skipped. | 
 **branchName** | **optional.String**| Name of the branch (for Git Experience). | 
 **templateApplied** | **optional.Bool**| If true, returns Pipeline YAML with Templates applied on it. | [default to false]
 **connectorRef** | **optional.String**| Identifier of the Harness Connector used for CRUD operations on the Entity (for Git Experience). | 
 **repoName** | **optional.String**| Name of the repository (for Git Experience). | 
 **loadFromCache** | **optional.String**| Flag to enable loading the remote pipeline from git or git cache | [default to false]
 **loadFromFallbackBranch** | **optional.Bool**| Flag to load the pipeline from the created non default branch | [default to false]
 **validateAsync** | **optional.Bool**| Flag to tell whether to start an asynchronous validation process or not | [default to false]

### Return type

[**PipelineGetResponseBody**](PipelineGetResponseBody.md)

### Authorization

[x-api-key](../README.md#x-api-key)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json, application/yaml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **GetPipelineMoveStatus**
> PipelineMoveStatusResponseBody GetPipelineMoveStatus(ctx, moveId, optional)
Get status of a pipeline move operation

Returns the current status of a pipeline move operation by its move record UUID.

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **moveId** | **string**| UUID of the pipeline move record | 
 **optional** | ***AccountPipelinesApiGetPipelineMoveStatusOpts** | optional parameters | nil if no parameters

### Optional Parameters
Optional parameters are passed through a pointer to a AccountPipelinesApiGetPipelineMoveStatusOpts struct
Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **harnessAccount** | **optional.String**| Slug field of the account the resource is scoped to. This is required for Authorization methods other than the x-api-key header. If you are using the x-api-key header, this can be skipped. | 

### Return type

[**PipelineMoveStatusResponseBody**](PipelineMoveStatusResponseBody.md)

### Authorization

[x-api-key](../README.md#x-api-key)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **GetPipelineValidateResultAcc**
> PipelineValidationResponseBody GetPipelineValidateResultAcc(ctx, uuid, optional)
Get Pipeline Validation Result

Get Pipeline Validation Result for given UUID

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **uuid** | **string**| UUID | 
 **optional** | ***AccountPipelinesApiGetPipelineValidateResultAccOpts** | optional parameters | nil if no parameters

### Optional Parameters
Optional parameters are passed through a pointer to a AccountPipelinesApiGetPipelineValidateResultAccOpts struct
Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **harnessAccount** | **optional.String**| Slug field of the account the resource is scoped to. This is required for Authorization methods other than the x-api-key header. If you are using the x-api-key header, this can be skipped. | 

### Return type

[**PipelineValidationResponseBody**](PipelineValidationResponseBody.md)

### Authorization

[x-api-key](../README.md#x-api-key)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json, application/yaml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **GetStepFqnListAcc**
> []StepFqnInfo GetStepFqnListAcc(ctx, body, optional)
Get Step FQN List

Extracts step identifiers and fully qualified names from the given pipeline YAML.

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **body** | [**StepFqnRequestBody**](StepFqnRequestBody.md)| Request body containing pipeline YAML for step FQN extraction. | 
 **optional** | ***AccountPipelinesApiGetStepFqnListAccOpts** | optional parameters | nil if no parameters

### Optional Parameters
Optional parameters are passed through a pointer to a AccountPipelinesApiGetStepFqnListAccOpts struct
Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **harnessAccount** | **optional.**| Slug field of the account the resource is scoped to. This is required for Authorization methods other than the x-api-key header. If you are using the x-api-key header, this can be skipped. | 

### Return type

[**[]StepFqnInfo**](StepFqnInfo.md)

### Authorization

[x-api-key](../README.md#x-api-key)

### HTTP request headers

 - **Content-Type**: application/json, application/yaml
 - **Accept**: application/json, application/yaml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **ImportPipelineFromGitAcc**
> PipelineSaveResponseBody ImportPipelineFromGitAcc(ctx, pipeline, optional)
Get Pipeline YAML from Git Repository

Fetches Pipeline YAML from Git Repository and saves a record for it in Harness

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **pipeline** | **string**| Pipeline identifier | 
 **optional** | ***AccountPipelinesApiImportPipelineFromGitAccOpts** | optional parameters | nil if no parameters

### Optional Parameters
Optional parameters are passed through a pointer to a AccountPipelinesApiImportPipelineFromGitAccOpts struct
Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**optional.Interface of PipelineImportRequestBody**](PipelineImportRequestBody.md)| Pipeline import request body | 
 **harnessAccount** | **optional.**| Slug field of the account the resource is scoped to. This is required for Authorization methods other than the x-api-key header. If you are using the x-api-key header, this can be skipped. | 
 **type_** | **optional.**| Type of the entity: &#x60;pipeline&#x60; or &#x60;workflow&#x60;. Defaults to &#x60;pipeline&#x60;. Applies to V1 YAML only. | 

### Return type

[**PipelineSaveResponseBody**](PipelineSaveResponseBody.md)

### Authorization

[x-api-key](../README.md#x-api-key)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **ListPipelinesAcc**
> []PipelineListResponseBody ListPipelinesAcc(ctx, optional)
List Pipelines

Returns a list of Pipelines.

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
 **optional** | ***AccountPipelinesApiListPipelinesAccOpts** | optional parameters | nil if no parameters

### Optional Parameters
Optional parameters are passed through a pointer to a AccountPipelinesApiListPipelinesAccOpts struct
Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **harnessAccount** | **optional.String**| Slug field of the account the resource is scoped to. This is required for Authorization methods other than the x-api-key header. If you are using the x-api-key header, this can be skipped. | 
 **page** | **optional.Int32**| Pagination page number strategy: Specify the page number within the paginated collection related to the number of items on each page. | [default to 0]
 **limit** | **optional.Int32**| Pagination: Number of items to return. | [default to 30]
 **searchTerm** | **optional.String**| This would be used to filter resources having attributes matching the search term. Note: Special regex characters (., *, +, ?, {}, [], \\, ()) will be treated as literal characters in the search, while others (^, $, |) retain their regex operator meaning. | 
 **sort** | **optional.String**| Parameter on the basis of which sorting is done. Use &#x60;last_executed&#x60; to sort by the time the Pipeline was last executed. | 
 **order** | **optional.String**| Order on the basis of which sorting is done. | 
 **module** | **optional.String**| Harness module which is part of the Pipeline. | 
 **filterIdentifier** | **optional.String**| Identifier of a saved Filter. | 
 **pipelineIdentifiers** | [**optional.Interface of []string**](string.md)| List of Pipeline identifiers on the basis of which the Pipelines are filtered. | 
 **name** | **optional.String**| Pipeline Name on the basis of which the Pipelines are filtered. | 
 **description** | **optional.String**| Pipeline Description on the basis of which the Pipelines are filtered. Note: Special regex characters (., *, +, ?, {}, [], \\, ()) will be treated as literal characters in the search, while others (^, $, |) retain their regex operator meaning. | 
 **tags** | [**optional.Interface of []string**](string.md)| Filter tags as a key:value pair. | 
 **serviceNames** | [**optional.Interface of []string**](string.md)| Service names on the basis of which the Pipelines are filtered. [CD] | 
 **envNames** | [**optional.Interface of []string**](string.md)| Names of Environments on the basis of which the Pipelines are filtered. [CD] | 
 **deploymentType** | **optional.String**| Deployment type on the basis of which the Pipelines are filtered. [CD] | 
 **repository** | **optional.String**| Repository name on the basis of which the Pipelines are filtered. [CI] | 
 **type_** | [**optional.Interface of []string**](string.md)| Types of entities to list. Defaults to &#x60;pipeline&#x60; only. | 
 **migrationStatus** | [**optional.Interface of []string**](string.md)| Filter V0 pipelines by V0-to-V1 migration status (requires PIPE_V0_TO_V1_CONVERSION). | 
 **upgradable** | **optional.Bool**| Filter V0 pipelines by whether an upgrade action is currently meaningful for them -- true for NOT_MIGRATED, FAILED, or MIGRATED-but-stale pipelines; false otherwise (requires PIPE_V0_TO_V1_CONVERSION). Combines with migration_status as AND when both are set. | 

### Return type

[**[]PipelineListResponseBody**](PipelineListResponseBody.md)

### Authorization

[x-api-key](../README.md#x-api-key)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json, application/yaml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **MoveConfigAcc**
> PipelineMoveConfigResponseBody MoveConfigAcc(ctx, pipeline, optional)
Move Pipeline YAML from inline to remote

Creates a remote entity by fetching pipeline YAML from Harness.

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **pipeline** | **string**| Pipeline identifier | 
 **optional** | ***AccountPipelinesApiMoveConfigAccOpts** | optional parameters | nil if no parameters

### Optional Parameters
Optional parameters are passed through a pointer to a AccountPipelinesApiMoveConfigAccOpts struct
Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**optional.Interface of PipelineMoveConfigRequestBody**](PipelineMoveConfigRequestBody.md)|  | 
 **harnessAccount** | **optional.**| Slug field of the account the resource is scoped to. This is required for Authorization methods other than the x-api-key header. If you are using the x-api-key header, this can be skipped. | 

### Return type

[**PipelineMoveConfigResponseBody**](PipelineMoveConfigResponseBody.md)

### Authorization

[x-api-key](../README.md#x-api-key)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **PatchPipelineAcc**
> PipelineCreateResponseBody PatchPipelineAcc(ctx, pipeline, optional)
Patch API for pipeline

Patch API for pipeline

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **pipeline** | **string**| Pipeline identifier | 
 **optional** | ***AccountPipelinesApiPatchPipelineAccOpts** | optional parameters | nil if no parameters

### Optional Parameters
Optional parameters are passed through a pointer to a AccountPipelinesApiPatchPipelineAccOpts struct
Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**optional.Interface of PipelinePatchRequestBody**](PipelinePatchRequestBody.md)|  | 
 **harnessAccount** | **optional.**| Slug field of the account the resource is scoped to. This is required for Authorization methods other than the x-api-key header. If you are using the x-api-key header, this can be skipped. | 

### Return type

[**PipelineCreateResponseBody**](PipelineCreateResponseBody.md)

### Authorization

[x-api-key](../README.md#x-api-key)

### HTTP request headers

 - **Content-Type**: application/merge-patch+json, application/json
 - **Accept**: application/json, application/yaml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **StartPipelineValidationEventAcc**
> PipelineValidationUuidResponseBody StartPipelineValidationEventAcc(ctx, pipeline, optional)
Start a Pipeline Validation Event

Starts a Pipeline Validation Event and returns the UUID of the Event created

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **pipeline** | **string**| Pipeline identifier | 
 **optional** | ***AccountPipelinesApiStartPipelineValidationEventAccOpts** | optional parameters | nil if no parameters

### Optional Parameters
Optional parameters are passed through a pointer to a AccountPipelinesApiStartPipelineValidationEventAccOpts struct
Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **harnessAccount** | **optional.String**| Slug field of the account the resource is scoped to. This is required for Authorization methods other than the x-api-key header. If you are using the x-api-key header, this can be skipped. | 
 **branchName** | **optional.String**| Name of the branch (for Git Experience). | 
 **connectorRef** | **optional.String**| Identifier of the Harness Connector used for CRUD operations on the Entity (for Git Experience). | 
 **repoName** | **optional.String**| Name of the repository (for Git Experience). | 
 **loadFromCache** | **optional.Bool**| Flag to enable loading the remote pipeline from git or git cache | [default to false]
 **loadFromFallbackBranch** | **optional.Bool**| Flag to load the pipeline from the created non default branch | 

### Return type

[**PipelineValidationUuidResponseBody**](PipelineValidationUUIDResponseBody.md)

### Authorization

[x-api-key](../README.md#x-api-key)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json, application/yaml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **UpdatePipelineAcc**
> PipelineCreateResponseBody UpdatePipelineAcc(ctx, body, pipeline, optional)
Update a Pipeline

Updates a Pipeline.

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **body** | [**PipelineUpdateRequestBody**](PipelineUpdateRequestBody.md)| Pipeline request body | 
  **pipeline** | **string**| Pipeline identifier | 
 **optional** | ***AccountPipelinesApiUpdatePipelineAccOpts** | optional parameters | nil if no parameters

### Optional Parameters
Optional parameters are passed through a pointer to a AccountPipelinesApiUpdatePipelineAccOpts struct
Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **harnessAccount** | **optional.**| Slug field of the account the resource is scoped to. This is required for Authorization methods other than the x-api-key header. If you are using the x-api-key header, this can be skipped. | 
 **isPublic** | **optional.**| Defines whether pipeline is globally accessible. | [default to false]

### Return type

[**PipelineCreateResponseBody**](PipelineCreateResponseBody.md)

### Authorization

[x-api-key](../README.md#x-api-key)

### HTTP request headers

 - **Content-Type**: application/json, application/yaml
 - **Accept**: application/json, application/yaml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **UpdatePipelineGitMetadataAcc**
> GitMetadataUpdateResponseBody UpdatePipelineGitMetadataAcc(ctx, pipeline, optional)
Update GitMetadata for Remote Pipelines

Update git-metadata in remote pipeline

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **pipeline** | **string**| Pipeline identifier | 
 **optional** | ***AccountPipelinesApiUpdatePipelineGitMetadataAccOpts** | optional parameters | nil if no parameters

### Optional Parameters
Optional parameters are passed through a pointer to a AccountPipelinesApiUpdatePipelineGitMetadataAccOpts struct
Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**optional.Interface of GitMetadataUpdateRequestBody**](GitMetadataUpdateRequestBody.md)|  | 
 **harnessAccount** | **optional.**| Slug field of the account the resource is scoped to. This is required for Authorization methods other than the x-api-key header. If you are using the x-api-key header, this can be skipped. | 

### Return type

[**GitMetadataUpdateResponseBody**](GitMetadataUpdateResponseBody.md)

### Authorization

[x-api-key](../README.md#x-api-key)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

