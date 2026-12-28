# {{classname}}

All URIs are relative to *http://app.harness.io*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CreateInputSetOrg**](OrgInputSetsApi.md#CreateInputSetOrg) | **Post** /v1/orgs/{org}/input-sets | Create an Input Set at Org Level
[**CreateOverlayInputSetOrg**](OrgInputSetsApi.md#CreateOverlayInputSetOrg) | **Post** /v1/orgs/{org}/input-sets/overlay | Create an Overlay Input Set at Org Level
[**DeleteInputSetOrg**](OrgInputSetsApi.md#DeleteInputSetOrg) | **Delete** /v1/orgs/{org}/input-sets/{input-set} | Delete an Input Set at Org Level
[**GetInputSetOrg**](OrgInputSetsApi.md#GetInputSetOrg) | **Get** /v1/orgs/{org}/input-sets/{input-set} | Retrieve an Input Set at Org Level
[**ListInputSetsOrg**](OrgInputSetsApi.md#ListInputSetsOrg) | **Get** /v1/orgs/{org}/input-sets | List Input Sets at Org Level
[**MergeInputSetsOrg**](OrgInputSetsApi.md#MergeInputSetsOrg) | **Post** /v1/orgs/{org}/input-sets/merge | Merge Input Sets at Org Level
[**UpdateInputSetOrg**](OrgInputSetsApi.md#UpdateInputSetOrg) | **Put** /v1/orgs/{org}/input-sets/{input-set} | Update an Input Set at Org Level
[**UpdateOverlayInputSetOrg**](OrgInputSetsApi.md#UpdateOverlayInputSetOrg) | **Put** /v1/orgs/{org}/input-sets/overlay/{input-set} | Update an Overlay Input Set at Org Level

# **CreateInputSetOrg**
> InputSetResponseBody CreateInputSetOrg(ctx, body, org, pipeline, optional)
Create an Input Set at Org Level

Creates an Input Set for an org-level Pipeline.

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **body** | [**InputSetCreateRequestBody**](InputSetCreateRequestBody.md)| Input Set create request body. | 
  **org** | **string**| Organization identifier | 
  **pipeline** | **string**| Pipeline identifier for the Input Set. | 
 **optional** | ***OrgInputSetsApiCreateInputSetOrgOpts** | optional parameters | nil if no parameters

### Optional Parameters
Optional parameters are passed through a pointer to a OrgInputSetsApiCreateInputSetOrgOpts struct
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

# **CreateOverlayInputSetOrg**
> OverlayInputSetResponseBody CreateOverlayInputSetOrg(ctx, body, org, pipeline, optional)
Create an Overlay Input Set at Org Level

Creates an Overlay Input Set for an org-level Pipeline.

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **body** | [**OverlayInputSetCreateRequestBody**](OverlayInputSetCreateRequestBody.md)| Overlay Input Set create request body. | 
  **org** | **string**| Organization identifier | 
  **pipeline** | **string**| Pipeline identifier for the Input Set. | 
 **optional** | ***OrgInputSetsApiCreateOverlayInputSetOrgOpts** | optional parameters | nil if no parameters

### Optional Parameters
Optional parameters are passed through a pointer to a OrgInputSetsApiCreateOverlayInputSetOrgOpts struct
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

# **DeleteInputSetOrg**
> DeleteInputSetOrg(ctx, org, inputSet, pipeline, optional)
Delete an Input Set at Org Level

Deletes an Input Set for an org-level Pipeline.

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **org** | **string**| Organization identifier | 
  **inputSet** | **string**| Input Set identifier | 
  **pipeline** | **string**| Pipeline identifier for the Input Set. | 
 **optional** | ***OrgInputSetsApiDeleteInputSetOrgOpts** | optional parameters | nil if no parameters

### Optional Parameters
Optional parameters are passed through a pointer to a OrgInputSetsApiDeleteInputSetOrgOpts struct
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

# **GetInputSetOrg**
> InputSetResponseBody GetInputSetOrg(ctx, org, inputSet, pipeline, optional)
Retrieve an Input Set at Org Level

Retrieves an Input Set for an org-level Pipeline.

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **org** | **string**| Organization identifier | 
  **inputSet** | **string**| Input Set identifier | 
  **pipeline** | **string**| Pipeline identifier for the Input Set. | 
 **optional** | ***OrgInputSetsApiGetInputSetOrgOpts** | optional parameters | nil if no parameters

### Optional Parameters
Optional parameters are passed through a pointer to a OrgInputSetsApiGetInputSetOrgOpts struct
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

# **ListInputSetsOrg**
> []InputSetResponseBody ListInputSetsOrg(ctx, org, pipeline, optional)
List Input Sets at Org Level

Returns a List of Input Sets for an org-level Pipeline.

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **org** | **string**| Organization identifier | 
  **pipeline** | **string**| Pipeline identifier for the Input Set. | 
 **optional** | ***OrgInputSetsApiListInputSetsOrgOpts** | optional parameters | nil if no parameters

### Optional Parameters
Optional parameters are passed through a pointer to a OrgInputSetsApiListInputSetsOrgOpts struct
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

# **MergeInputSetsOrg**
> MergeInputSetResponseBody MergeInputSetsOrg(ctx, org, pipeline, optional)
Merge Input Sets at Org Level

Merges Input Sets for an org-level Pipeline.

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **org** | **string**| Organization identifier | 
  **pipeline** | **string**| Pipeline identifier for the Input Set. | 
 **optional** | ***OrgInputSetsApiMergeInputSetsOrgOpts** | optional parameters | nil if no parameters

### Optional Parameters
Optional parameters are passed through a pointer to a OrgInputSetsApiMergeInputSetsOrgOpts struct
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

# **UpdateInputSetOrg**
> InputSetResponseBody UpdateInputSetOrg(ctx, body, org, inputSet, pipeline, optional)
Update an Input Set at Org Level

Updates an Input Set for an org-level Pipeline.

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **body** | [**InputSetUpdateRequestBody**](InputSetUpdateRequestBody.md)| Input Set update request body | 
  **org** | **string**| Organization identifier | 
  **inputSet** | **string**| Input Set identifier | 
  **pipeline** | **string**| Pipeline identifier for the Input Set. | 
 **optional** | ***OrgInputSetsApiUpdateInputSetOrgOpts** | optional parameters | nil if no parameters

### Optional Parameters
Optional parameters are passed through a pointer to a OrgInputSetsApiUpdateInputSetOrgOpts struct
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

# **UpdateOverlayInputSetOrg**
> OverlayInputSetResponseBody UpdateOverlayInputSetOrg(ctx, body, org, inputSet, pipeline, optional)
Update an Overlay Input Set at Org Level

Updates an Overlay Input Set for an org-level Pipeline.

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **body** | [**OverlayInputSetUpdateRequestBody**](OverlayInputSetUpdateRequestBody.md)| Overlay Input Set update request body. | 
  **org** | **string**| Organization identifier | 
  **inputSet** | **string**| Input Set identifier | 
  **pipeline** | **string**| Pipeline identifier for the Input Set. | 
 **optional** | ***OrgInputSetsApiUpdateOverlayInputSetOrgOpts** | optional parameters | nil if no parameters

### Optional Parameters
Optional parameters are passed through a pointer to a OrgInputSetsApiUpdateOverlayInputSetOrgOpts struct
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

