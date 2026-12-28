# InputsResponseBody

## Properties
Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Inputs** | [***interface{}**](interface{}.md) |  | [optional] [default to null]
**TemplateYaml** | **string** |  | [optional] [default to null]
**ResolvedYaml** | **string** |  | [optional] [default to null]
**HasInputSets** | **bool** |  | [optional] [default to null]
**ReplacedExpressions** | **[]string** |  | [optional] [default to null]
**ReplacedExpressionsPerStage** | [***interface{}**](interface{}.md) |  | [optional] [default to null]
**Modules** | **[]string** |  | [optional] [default to null]
**Overlay** | [***interface{}**](interface{}.md) | Stage inputs to ask for on the run form, as &#x60;stages: [{id, name, inputs}]&#x60;. Each input carries its type schema and &#x60;value: &lt;+input&gt;&#x60;. Includes the inputs of stage templates. | [optional] [default to null]

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)

