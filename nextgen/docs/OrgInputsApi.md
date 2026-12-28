# {{classname}}

All URIs are relative to *http://app.harness.io*

Method | HTTP request | Description
------------- | ------------- | -------------
[**GetPipelineInputsOrg**](OrgInputsApi.md#GetPipelineInputsOrg) | **Post** /v1/orgs/{org}/pipelines/{pipeline}/inputs | Get Pipeline Inputs

# **GetPipelineInputsOrg**
> InputsResponseBody GetPipelineInputsOrg(ctx, org, pipeline, optional)
Get Pipeline Inputs

Return Inputs for an org-level Pipeline.

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **org** | **string**| Organization identifier | 
  **pipeline** | **string**| Pipeline identifier | 
 **optional** | ***OrgInputsApiGetPipelineInputsOrgOpts** | optional parameters | nil if no parameters

### Optional Parameters
Optional parameters are passed through a pointer to a OrgInputsApiGetPipelineInputsOrgOpts struct
Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------


 **body** | [**optional.Interface of InputSetTemplateRequestBody**](InputSetTemplateRequestBody.md)|  | 
 **loadFromCache** | **optional.**| Flag to indicate if the data should be loaded from cache | [default to false]
 **harnessAccount** | **optional.**| Slug field of the account the resource is scoped to. This is required for Authorization methods other than the x-api-key header. If you are using the x-api-key header, this can be skipped. | 
 **branchName** | **optional.**| Name of the branch (for Git Experience). | 
 **repoName** | **optional.**| Name of the repository (for Git Experience). | 
 **isHarnessCodeRepo** | **optional.**| Is Git Experience repo harness code. | 
 **connectorRef** | **optional.**| Identifier of the Harness Connector used for CRUD operations on the Entity (for Git Experience). | 

### Return type

[**InputsResponseBody**](InputsResponseBody.md)

### Authorization

[x-api-key](../README.md#x-api-key)

### HTTP request headers

 - **Content-Type**: application/json, application/yaml
 - **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

