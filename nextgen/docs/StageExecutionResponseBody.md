# StageExecutionResponseBody

## Properties
Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**StageIdentifier** | **string** | Stage Identifier | [optional] [default to null]
**StageName** | **string** | Stage Name | [optional] [default to null]
**Message** | **string** | Warning message for Selective stage execution. | [optional] [default to null]
**IsToBeBlocked** | **bool** | Checks if there is a dependency and stage cannot be run individually. | [optional] [default to null]
**StagesRequired** | **[]string** | Stages that needs to be ran along with this stage as there is a dependency. | [optional] [default to null]

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)

