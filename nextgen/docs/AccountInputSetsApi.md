# {{classname}}

All URIs are relative to *http://app.harness.io*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CreateInputSetAccount**](AccountInputSetsApi.md#CreateInputSetAccount) | **Post** /v1/input-sets | Create an Input Set at Account Level
[**CreateOverlayInputSetAccount**](AccountInputSetsApi.md#CreateOverlayInputSetAccount) | **Post** /v1/input-sets/overlay | Create an Overlay Input Set at Account Level
[**DeleteInputSetAccount**](AccountInputSetsApi.md#DeleteInputSetAccount) | **Delete** /v1/input-sets/{input-set} | Delete an Input Set at Account Level
[**GetInputSetAccount**](AccountInputSetsApi.md#GetInputSetAccount) | **Get** /v1/input-sets/{input-set} | Retrieve an Input Set at Account Level
[**ListInputSetsAccount**](AccountInputSetsApi.md#ListInputSetsAccount) | **Get** /v1/input-sets | List Input Sets at Account Level
[**MergeInputSetsAccount**](AccountInputSetsApi.md#MergeInputSetsAccount) | **Post** /v1/input-sets/merge | Merge Input Sets at Account Level
[**UpdateInputSetAccount**](AccountInputSetsApi.md#UpdateInputSetAccount) | **Put** /v1/input-sets/{input-set} | Update an Input Set at Account Level
[**UpdateOverlayInputSetAccount**](AccountInputSetsApi.md#UpdateOverlayInputSetAccount) | **Put** /v1/input-sets/overlay/{input-set} | Update an Overlay Input Set at Account Level

# **CreateInputSetAccount**
> InputSetResponseBody CreateInputSetAccount(ctx, body, pipeline, optional)
Create an Input Set at Account Level

Creates an Input Set for an account-level Pipeline.

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **body** | [**InputSetCreateRequestBody**](InputSetCreateRequestBody.md)| Input Set create request body. | 
  **pipeline** | **string**| Pipeline identifier for the Input Set. | 
 **optional** | ***AccountInputSetsApiCreateInputSetAccountOpts** | optional parameters | nil if no parameters

### Optional Parameters
Optional parameters are passed through a pointer to a AccountInputSetsApiCreateInputSetAccountOpts struct
Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **harnessAccount** | **optional.**| Slug field of the account the resource is scoped to. This is required for Authorization methods other than the x-api-key header. If you are using the x-api-key header, this can be skipped. | 

### Return type

[**InputSetResponseBody**](InputSetResponseBody.md)

### Authorization

[x-api-key](../README.md#x-api-key)

### HTTP request headers

 - **Content-Type**: application/json, application/yaml
 - **Accept**: application/json, application/yaml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **CreateOverlayInputSetAccount**
> OverlayInputSetResponseBody CreateOverlayInputSetAccount(ctx, body, pipeline, optional)
Create an Overlay Input Set at Account Level

Creates an Overlay Input Set for an account-level Pipeline.

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **body** | [**OverlayInputSetCreateRequestBody**](OverlayInputSetCreateRequestBody.md)| Overlay Input Set create request body. | 
  **pipeline** | **string**| Pipeline identifier for the Input Set. | 
 **optional** | ***AccountInputSetsApiCreateOverlayInputSetAccountOpts** | optional parameters | nil if no parameters

### Optional Parameters
Optional parameters are passed through a pointer to a AccountInputSetsApiCreateOverlayInputSetAccountOpts struct
Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **harnessAccount** | **optional.**| Slug field of the account the resource is scoped to. This is required for Authorization methods other than the x-api-key header. If you are using the x-api-key header, this can be skipped. | 

### Return type

[**OverlayInputSetResponseBody**](OverlayInputSetResponseBody.md)

### Authorization

[x-api-key](../README.md#x-api-key)

### HTTP request headers

 - **Content-Type**: application/json, application/yaml
 - **Accept**: application/json, application/yaml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **DeleteInputSetAccount**
> DeleteInputSetAccount(ctx, inputSet, pipeline, optional)
Delete an Input Set at Account Level

Deletes an Input Set for an account-level Pipeline.

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **inputSet** | **string**| Input Set identifier | 
  **pipeline** | **string**| Pipeline identifier for the Input Set. | 
 **optional** | ***AccountInputSetsApiDeleteInputSetAccountOpts** | optional parameters | nil if no parameters

### Optional Parameters
Optional parameters are passed through a pointer to a AccountInputSetsApiDeleteInputSetAccountOpts struct
Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **harnessAccount** | **optional.String**| Slug field of the account the resource is scoped to. This is required for Authorization methods other than the x-api-key header. If you are using the x-api-key header, this can be skipped. | 

### Return type

 (empty response body)

### Authorization

[x-api-key](../README.md#x-api-key)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: Not defined

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **GetInputSetAccount**
> InputSetResponseBody GetInputSetAccount(ctx, inputSet, pipeline, optional)
Retrieve an Input Set at Account Level

Retrieves an Input Set for an account-level Pipeline.

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **inputSet** | **string**| Input Set identifier | 
  **pipeline** | **string**| Pipeline identifier for the Input Set. | 
 **optional** | ***AccountInputSetsApiGetInputSetAccountOpts** | optional parameters | nil if no parameters

### Optional Parameters
Optional parameters are passed through a pointer to a AccountInputSetsApiGetInputSetAccountOpts struct
Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **harnessAccount** | **optional.String**| Slug field of the account the resource is scoped to. This is required for Authorization methods other than the x-api-key header. If you are using the x-api-key header, this can be skipped. | 
 **branchName** | **optional.String**| Name of the branch (for Git Experience). | 
 **parentEntityConnectorRef** | **optional.String**| Connector reference for Parent Entity (Pipeline). | 
 **parentEntityRepoName** | **optional.String**| Repository name for Parent Entity (Pipeline). | 
 **isHarnessCodeRepo** | **optional.Bool**| Is Git Experience repo harness code. | 
 **loadFromFallbackBranch** | **optional.Bool**| Flag to load the pipeline from the created non default branch | [default to false]
 **loadFromCache** | **optional.String**| Specifies whether the remote pipeline should be loaded from Git or Git cache. | [default to false]

### Return type

[**InputSetResponseBody**](InputSetResponseBody.md)

### Authorization

[x-api-key](../README.md#x-api-key)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json, application/yaml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **ListInputSetsAccount**
> []InputSetResponseBody ListInputSetsAccount(ctx, pipeline, optional)
List Input Sets at Account Level

Returns a List of Input Sets for an account-level Pipeline.

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **pipeline** | **string**| Pipeline identifier for the Input Set. | 
 **optional** | ***AccountInputSetsApiListInputSetsAccountOpts** | optional parameters | nil if no parameters

### Optional Parameters
Optional parameters are passed through a pointer to a AccountInputSetsApiListInputSetsAccountOpts struct
Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **harnessAccount** | **optional.String**| Slug field of the account the resource is scoped to. This is required for Authorization methods other than the x-api-key header. If you are using the x-api-key header, this can be skipped. | 
 **page** | **optional.Int32**| Pagination page number strategy: Specify the page number within the paginated collection related to the number of items on each page. | [default to 0]
 **limit** | **optional.Int32**| Pagination: Number of items to return. | [default to 30]
 **searchTerm** | **optional.String**| This would be used to filter resources having attributes matching the search term. | 
 **sort** | **optional.String**| Parameter on the basis of which sorting is done. | 
 **order** | **optional.String**| Order on the basis of which sorting is done. | 

### Return type

[**[]InputSetResponseBody**](InputSetResponseBody.md)

### Authorization

[x-api-key](../README.md#x-api-key)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json, application/yaml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **MergeInputSetsAccount**
> MergeInputSetResponseBody MergeInputSetsAccount(ctx, pipeline, optional)
Merge Input Sets at Account Level

Merges Input Sets for an account-level Pipeline.

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **pipeline** | **string**| Pipeline identifier for the Input Set. | 
 **optional** | ***AccountInputSetsApiMergeInputSetsAccountOpts** | optional parameters | nil if no parameters

### Optional Parameters
Optional parameters are passed through a pointer to a AccountInputSetsApiMergeInputSetsAccountOpts struct
Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------

 **body** | [**optional.Interface of MergeInputSetRequestBody**](MergeInputSetRequestBody.md)|  | 
 **harnessAccount** | **optional.**| Slug field of the account the resource is scoped to. This is required for Authorization methods other than the x-api-key header. If you are using the x-api-key header, this can be skipped. | 
 **loadFromCache** | **optional.**| Flag to enable loading the remote Pipeline from git or git cache | 
 **pipelineRepoId** | **optional.**| Github Repo identifier of the Pipeline to which the Input Sets belong | 
 **pipelineBranch** | **optional.**| Github branch of the Pipeline to which the Input Sets belong | 
 **branchName** | **optional.**| Name of the branch (for Git Experience). | 
 **parentEntityConnectorRef** | **optional.**| Connector reference for Parent Entity (Pipeline). | 
 **parentEntityRepoName** | **optional.**| Repository name for Parent Entity (Pipeline). | 
 **inputSetBranchName** | **optional.**| It will fetch the input set from this particular branch | 

### Return type

[**MergeInputSetResponseBody**](MergeInputSetResponseBody.md)

### Authorization

[x-api-key](../README.md#x-api-key)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **UpdateInputSetAccount**
> InputSetResponseBody UpdateInputSetAccount(ctx, body, inputSet, pipeline, optional)
Update an Input Set at Account Level

Updates an Input Set for an account-level Pipeline.

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **body** | [**InputSetUpdateRequestBody**](InputSetUpdateRequestBody.md)| Input Set update request body | 
  **inputSet** | **string**| Input Set identifier | 
  **pipeline** | **string**| Pipeline identifier for the Input Set. | 
 **optional** | ***AccountInputSetsApiUpdateInputSetAccountOpts** | optional parameters | nil if no parameters

### Optional Parameters
Optional parameters are passed through a pointer to a AccountInputSetsApiUpdateInputSetAccountOpts struct
Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **harnessAccount** | **optional.**| Slug field of the account the resource is scoped to. This is required for Authorization methods other than the x-api-key header. If you are using the x-api-key header, this can be skipped. | 

### Return type

[**InputSetResponseBody**](InputSetResponseBody.md)

### Authorization

[x-api-key](../README.md#x-api-key)

### HTTP request headers

 - **Content-Type**: application/json, application/yaml
 - **Accept**: application/json, application/yaml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **UpdateOverlayInputSetAccount**
> OverlayInputSetResponseBody UpdateOverlayInputSetAccount(ctx, body, inputSet, pipeline, optional)
Update an Overlay Input Set at Account Level

Updates an Overlay Input Set for an account-level Pipeline.

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **body** | [**OverlayInputSetUpdateRequestBody**](OverlayInputSetUpdateRequestBody.md)| Overlay Input Set update request body. | 
  **inputSet** | **string**| Input Set identifier | 
  **pipeline** | **string**| Pipeline identifier for the Input Set. | 
 **optional** | ***AccountInputSetsApiUpdateOverlayInputSetAccountOpts** | optional parameters | nil if no parameters

### Optional Parameters
Optional parameters are passed through a pointer to a AccountInputSetsApiUpdateOverlayInputSetAccountOpts struct
Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **harnessAccount** | **optional.**| Slug field of the account the resource is scoped to. This is required for Authorization methods other than the x-api-key header. If you are using the x-api-key header, this can be skipped. | 
 **ifMatch** | **optional.**| Entity version from a prior GET response (optional concurrency control). | 

### Return type

[**OverlayInputSetResponseBody**](OverlayInputSetResponseBody.md)

### Authorization

[x-api-key](../README.md#x-api-key)

### HTTP request headers

 - **Content-Type**: application/json, application/yaml
 - **Accept**: application/json, application/yaml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

