# {{classname}}

All URIs are relative to *http://app.harness.io*

Method | HTTP request | Description
------------- | ------------- | -------------
[**CreateTriggerOrg**](OrgTriggersApi.md#CreateTriggerOrg) | **Post** /v1/orgs/{org}/pipelines/{pipeline}/triggers | Create a Trigger at Org Level
[**DeleteTriggerOrg**](OrgTriggersApi.md#DeleteTriggerOrg) | **Delete** /v1/orgs/{org}/pipelines/{pipeline}/triggers/{trigger} | Delete a Trigger at Org Level
[**GetTriggerOrg**](OrgTriggersApi.md#GetTriggerOrg) | **Get** /v1/orgs/{org}/pipelines/{pipeline}/triggers/{trigger} | Retrieve a Trigger at Org Level
[**UpdateTriggerOrg**](OrgTriggersApi.md#UpdateTriggerOrg) | **Put** /v1/orgs/{org}/pipelines/{pipeline}/triggers/{trigger} | Update a Trigger at Org Level

# **CreateTriggerOrg**
> TriggerResponseBody CreateTriggerOrg(ctx, body, org, pipeline, optional)
Create a Trigger at Org Level

Create a Trigger for an org-level pipeline.

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **body** | [**TriggerCreateRequestBody**](TriggerCreateRequestBody.md)| Trigger create request body | 
  **org** | **string**| Organization identifier | 
  **pipeline** | **string**| Pipeline identifier | 
 **optional** | ***OrgTriggersApiCreateTriggerOrgOpts** | optional parameters | nil if no parameters

### Optional Parameters
Optional parameters are passed through a pointer to a OrgTriggersApiCreateTriggerOrgOpts struct
Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **ignoreError** | **optional.**|  | 
 **harnessAccount** | **optional.**| Slug field of the account the resource is scoped to. This is required for Authorization methods other than the x-api-key header. If you are using the x-api-key header, this can be skipped. | 
 **isUnifiedPipelineFlow** | **optional.**| Flag to indicate if the trigger is being created/updated from the unified pipeline flow. | [default to false]

### Return type

[**TriggerResponseBody**](TriggerResponseBody.md)

### Authorization

[x-api-key](../README.md#x-api-key)

### HTTP request headers

 - **Content-Type**: application/json, application/yaml
 - **Accept**: application/json, application/yaml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **DeleteTriggerOrg**
> DeleteTriggerOrg(ctx, org, pipeline, trigger, optional)
Delete a Trigger at Org Level

Deletes a Trigger for an org-level pipeline.

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **org** | **string**| Organization identifier | 
  **pipeline** | **string**| Pipeline identifier | 
  **trigger** | **string**| Trigger identifier | 
 **optional** | ***OrgTriggersApiDeleteTriggerOrgOpts** | optional parameters | nil if no parameters

### Optional Parameters
Optional parameters are passed through a pointer to a OrgTriggersApiDeleteTriggerOrgOpts struct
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

# **GetTriggerOrg**
> TriggerGetResponseBody GetTriggerOrg(ctx, org, pipeline, trigger, optional)
Retrieve a Trigger at Org Level

Retrieve a Trigger for an org-level pipeline.

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **org** | **string**| Organization identifier | 
  **pipeline** | **string**| Pipeline identifier | 
  **trigger** | **string**| Trigger identifier | 
 **optional** | ***OrgTriggersApiGetTriggerOrgOpts** | optional parameters | nil if no parameters

### Optional Parameters
Optional parameters are passed through a pointer to a OrgTriggersApiGetTriggerOrgOpts struct
Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------



 **harnessAccount** | **optional.String**| Slug field of the account the resource is scoped to. This is required for Authorization methods other than the x-api-key header. If you are using the x-api-key header, this can be skipped. | 
 **branchName** | **optional.String**| Name of the branch (for Git Experience). | 
 **loadFromCache** | **optional.String**| Flag to enable loading the remote trigger from git or git cache | [default to false]
 **loadFromFallbackBranch** | **optional.Bool**| Flag to load the remote trigger from its fallback branch when it is not found on the requested branch | [default to false]

### Return type

[**TriggerGetResponseBody**](TriggerGetResponseBody.md)

### Authorization

[x-api-key](../README.md#x-api-key)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json, application/yaml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **UpdateTriggerOrg**
> TriggerResponseBody UpdateTriggerOrg(ctx, body, org, pipeline, trigger, optional)
Update a Trigger at Org Level

Updates a Trigger for an org-level pipeline.

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **body** | [**TriggerUpdateRequestBody**](TriggerUpdateRequestBody.md)| Trigger update request body | 
  **org** | **string**| Organization identifier | 
  **pipeline** | **string**| Pipeline identifier | 
  **trigger** | **string**| Trigger identifier | 
 **optional** | ***OrgTriggersApiUpdateTriggerOrgOpts** | optional parameters | nil if no parameters

### Optional Parameters
Optional parameters are passed through a pointer to a OrgTriggersApiUpdateTriggerOrgOpts struct
Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------




 **harnessAccount** | **optional.**| Slug field of the account the resource is scoped to. This is required for Authorization methods other than the x-api-key header. If you are using the x-api-key header, this can be skipped. | 
 **ignoreError** | **optional.**|  | 
 **isUnifiedPipelineFlow** | **optional.**| Flag to indicate if the trigger is being created/updated from the unified pipeline flow. | [default to false]

### Return type

[**TriggerResponseBody**](TriggerResponseBody.md)

### Authorization

[x-api-key](../README.md#x-api-key)

### HTTP request headers

 - **Content-Type**: application/json, application/yaml
 - **Accept**: application/json, application/yaml

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

