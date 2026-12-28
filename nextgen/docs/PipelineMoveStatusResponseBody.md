# PipelineMoveStatusResponseBody

## Properties
Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**MoveId** | **string** | UUID of the move record | [optional] [default to null]
**PipelineIdentifier** | **string** | Identifier of the pipeline | [optional] [default to null]
**Status** | **string** | Current status of the pipeline move operation | [optional] [default to null]
**Source** | [***PipelineMoveScopeBody**](PipelineMoveScopeBody.md) |  | [optional] [default to null]
**Target** | [***PipelineMoveScopeBody**](PipelineMoveScopeBody.md) |  | [optional] [default to null]
**FailureInfo** | **string** | Reason for failure or stall, null if successful | [optional] [default to null]
**WarningInfo** | **string** | Non-fatal warning message, null if no issues | [optional] [default to null]
**StartedAt** | **int64** | Epoch milliseconds when the move was initiated | [optional] [default to null]
**EndedAt** | **int64** | Epoch milliseconds when the move fully completed, null while in progress | [optional] [default to null]

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)

