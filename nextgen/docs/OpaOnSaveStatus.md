# OpaOnSaveStatus

## Properties
Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Status** | **string** | OPA evaluation status. | [optional] [default to null]
**RepoUrl** | **string** | Git repository URL of the evaluated entity. | [optional] [default to null]
**FilePath** | **string** | File path of the pipeline in the repository. | [optional] [default to null]
**EvaluatedAtCommitId** | **string** | Commit ID at which the evaluation was performed. | [optional] [default to null]
**LastValidCommitId** | **string** | Last commit ID that passed OPA evaluation cleanly. | [optional] [default to null]
**EvaluatedAt** | **int64** | Epoch millis when the evaluation was performed. | [optional] [default to null]
**Message** | **string** | Aggregated deny messages from policy violations; empty for passing evaluations. | [optional] [default to null]
**CurrentCommitId** | **string** | Commit ID of the pipeline version being viewed/validated; compare with evaluated_at_commit_id to detect staleness. | [optional] [default to null]
**GovernanceMetadata** | [***PipelineGovernanceMetadata**](PipelineGovernanceMetadata.md) |  | [optional] [default to null]

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)

