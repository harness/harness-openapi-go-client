# OverlayInputSetResponseBody

## Properties
Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AccountId** | **string** | Account identifier. | [optional] [default to null]
**Org** | **string** | Organization identifier. | [optional] [default to null]
**Project** | **string** | Project identifier. | [optional] [default to null]
**Pipeline** | **string** | Pipeline identifier. | [optional] [default to null]
**Identifier** | **string** | Overlay Input Set identifier. | [optional] [default to null]
**Name** | **string** | Overlay Input Set name. | [optional] [default to null]
**Description** | **string** | Overlay Input Set description. | [optional] [default to null]
**InputSetReferences** | **[]string** | Referenced input set identifiers merged by this overlay. | [optional] [default to null]
**OverlayInputSetYaml** | **string** | Overlay Input Set YAML. | [optional] [default to null]
**Tags** | **map[string]string** | Tags for the Overlay Input Set. | [optional] [default to null]
**IsOutdated** | **bool** | Whether the overlay is outdated relative to referenced input sets. | [optional] [default to null]
**IsErrorResponse** | **bool** | Whether the response represents a validation error state. | [optional] [default to null]
**InvalidInputSetReferences** | **map[string]string** | Map of invalid referenced input set identifiers to error messages. | [optional] [default to null]
**StoreType** | **string** | Specifies whether the Entity is stored inline or remotely (Git Experience). | [optional] [default to null]
**ConnectorRef** | **string** | Identifier of the Harness Connector used for CRUD operations (Git Experience). | [optional] [default to null]
**GitDetails** | [***GitDetails**](GitDetails.md) |  | [optional] [default to null]

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)

