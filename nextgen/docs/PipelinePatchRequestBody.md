# PipelinePatchRequestBody

## Properties
Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**PipelineYaml** | **string** | Pipeline YAML (to be passed as a String). | [optional] [default to null]
**Name** | **string** | Pipeline Name. | [optional] [default to null]
**Desc** | **string** | Pipeline Description. Omit to leave unchanged; send null or an empty string to clear it. | [optional] [default to null]
**Tags** | **map[string]string** | Pipeline Tags. Omit to leave unchanged; send null or an empty object to clear them. | [optional] [default to null]
**AllowDynamicExecutions** | **bool** | Allow dynamic executions of Pipeline | [optional] [default to null]
**GitDetails** | [***GitUpdateDetails**](GitUpdateDetails.md) |  | [optional] [default to null]
**Version** | **string** | Version of pipeline yaml, should be one of \&quot;0\&quot; or \&quot;1\&quot; | [optional] [default to null]

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)

