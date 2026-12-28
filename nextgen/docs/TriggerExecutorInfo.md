# TriggerExecutorInfo

## Properties
Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Uuid** | **string** | User UUID or service account identifier. | [default to null]
**Type_** | **string** | Type of trigger executor. | [default to null]
**Name** | **string** | Display name of the executor. The server replaces this with the canonical value on save. | [optional] [default to null]
**Email** | **string** | Email address of the executor. The server replaces this with the canonical value on save. | [optional] [default to null]
**AccountIdentifier** | **string** | Account identifier for a service account executor. | [optional] [default to null]
**OrgIdentifier** | **string** | Organization identifier for an organization or project scoped service account executor. | [optional] [default to null]
**ProjectIdentifier** | **string** | Project identifier for a project scoped service account executor. | [optional] [default to null]
**UniqueId** | **string** | Internal unique identifier of the executor. The server populates this value on save. | [optional] [default to null]

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)

