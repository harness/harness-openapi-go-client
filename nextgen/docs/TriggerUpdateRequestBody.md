# TriggerUpdateRequestBody

## Properties
Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Description** | **string** |  | [optional] [default to null]
**Enabled** | **bool** | boolean for enabling the trigger | [optional] [default to null]
**EncryptedWebhookSecretIdentifier** | **string** | encrypted webhook secret identifier | [optional] [default to null]
**Identifier** | **string** | Trigger identifier | [default to null]
**Name** | **string** | trigger name | [default to null]
**PipelineBranchName** | **string** | pipeline branch name in case of remote pipeline | [optional] [default to null]
**Yaml** | **string** | trigger yaml | [default to null]
**Tags** | **map[string]string** | trigger tags | [optional] [default to null]
**ExecutorInfo** | [***TriggerExecutorInfo**](TriggerExecutorInfo.md) |  | [optional] [default to null]
**GitDetails** | [***GitUpdateDetails**](GitUpdateDetails.md) |  | [optional] [default to null]

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)

