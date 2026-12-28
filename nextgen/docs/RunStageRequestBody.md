# RunStageRequestBody

## Properties
Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Inputs** | [**map[string]interface{}**](interface{}.md) | Inputs for V1 Pipeline if it contains Runtime Inputs. | [optional] [default to null]
**InputsYaml** | **string** | Inputs yaml of the Pipeline. | [optional] [default to null]
**StageIdentifiers** | **[]string** | List of stages to run. | [optional] [default to null]
**ExpressionValues** | **map[string]string** | If any selected stage to execute has expressions, then this map contains expressions with its corresponding values. | [optional] [default to null]

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)

