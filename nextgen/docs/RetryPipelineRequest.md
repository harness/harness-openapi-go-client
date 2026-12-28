# RetryPipelineRequest

## Properties
Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Inputs** | [**map[string]interface{}**](interface{}.md) | Inputs values to be used for the retry execution. If not provided, values from the previous execution will be used. | [optional] [default to null]
**InputsYaml** | **string** | Runtime Input YAML to be used for the retry execution. This will be empty by default if pipeline does not contains runtime inputs | [optional] [default to null]
**ExpressionValues** | **map[string]string** | Expression values to be used for the retry execution. If not provided, values from the previous execution will be used. | [optional] [default to null]

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)

