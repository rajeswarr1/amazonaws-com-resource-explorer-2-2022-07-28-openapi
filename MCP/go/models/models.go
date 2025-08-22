package models

import (
	"context"
	"github.com/mark3labs/mcp-go/mcp"
)

type Tool struct {
	Definition mcp.Tool
	Handler    func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error)
}

// ResourceCount represents the ResourceCount schema from the OpenAPI specification
type ResourceCount struct {
	Complete interface{} `json:"Complete,omitempty"`
	Totalresources interface{} `json:"TotalResources,omitempty"`
}

// UpdateViewInput represents the UpdateViewInput schema from the OpenAPI specification
type UpdateViewInput struct {
	Filters interface{} `json:"Filters,omitempty"`
	Includedproperties interface{} `json:"IncludedProperties,omitempty"`
	Viewarn interface{} `json:"ViewArn"`
}

// SearchInput represents the SearchInput schema from the OpenAPI specification
type SearchInput struct {
	Maxresults interface{} `json:"MaxResults,omitempty"`
	Nexttoken interface{} `json:"NextToken,omitempty"`
	Querystring interface{} `json:"QueryString"`
	Viewarn interface{} `json:"ViewArn,omitempty"`
}

// TagResourceInput represents the TagResourceInput schema from the OpenAPI specification
type TagResourceInput struct {
	Tags interface{} `json:"Tags,omitempty"`
}

// ListSupportedResourceTypesOutput represents the ListSupportedResourceTypesOutput schema from the OpenAPI specification
type ListSupportedResourceTypesOutput struct {
	Nexttoken interface{} `json:"NextToken,omitempty"`
	Resourcetypes interface{} `json:"ResourceTypes,omitempty"`
}

// GetViewOutput represents the GetViewOutput schema from the OpenAPI specification
type GetViewOutput struct {
	Tags interface{} `json:"Tags,omitempty"`
	View interface{} `json:"View,omitempty"`
}

// IncludedProperty represents the IncludedProperty schema from the OpenAPI specification
type IncludedProperty struct {
	Name interface{} `json:"Name"`
}

// View represents the View schema from the OpenAPI specification
type View struct {
	Includedproperties interface{} `json:"IncludedProperties,omitempty"`
	Lastupdatedat interface{} `json:"LastUpdatedAt,omitempty"`
	Owner interface{} `json:"Owner,omitempty"`
	Scope interface{} `json:"Scope,omitempty"`
	Viewarn interface{} `json:"ViewArn,omitempty"`
	Filters interface{} `json:"Filters,omitempty"`
}

// ListTagsForResourceInput represents the ListTagsForResourceInput schema from the OpenAPI specification
type ListTagsForResourceInput struct {
}

// TagMap represents the TagMap schema from the OpenAPI specification
type TagMap struct {
}

// ListTagsForResourceOutput represents the ListTagsForResourceOutput schema from the OpenAPI specification
type ListTagsForResourceOutput struct {
	Tags interface{} `json:"Tags,omitempty"`
}

// BatchGetViewError represents the BatchGetViewError schema from the OpenAPI specification
type BatchGetViewError struct {
	Errormessage interface{} `json:"ErrorMessage"`
	Viewarn interface{} `json:"ViewArn"`
}

// CreateViewInput represents the CreateViewInput schema from the OpenAPI specification
type CreateViewInput struct {
	Clienttoken interface{} `json:"ClientToken,omitempty"`
	Filters interface{} `json:"Filters,omitempty"`
	Includedproperties interface{} `json:"IncludedProperties,omitempty"`
	Tags interface{} `json:"Tags,omitempty"`
	Viewname interface{} `json:"ViewName"`
}

// SearchFilter represents the SearchFilter schema from the OpenAPI specification
type SearchFilter struct {
	Filterstring interface{} `json:"FilterString"`
}

// ListViewsInput represents the ListViewsInput schema from the OpenAPI specification
type ListViewsInput struct {
	Maxresults interface{} `json:"MaxResults,omitempty"`
	Nexttoken interface{} `json:"NextToken,omitempty"`
}

// CreateIndexOutput represents the CreateIndexOutput schema from the OpenAPI specification
type CreateIndexOutput struct {
	Arn interface{} `json:"Arn,omitempty"`
	Createdat interface{} `json:"CreatedAt,omitempty"`
	State interface{} `json:"State,omitempty"`
}

// ListIndexesInput represents the ListIndexesInput schema from the OpenAPI specification
type ListIndexesInput struct {
	Regions interface{} `json:"Regions,omitempty"`
	TypeField interface{} `json:"Type,omitempty"`
	Maxresults interface{} `json:"MaxResults,omitempty"`
	Nexttoken interface{} `json:"NextToken,omitempty"`
}

// SupportedResourceType represents the SupportedResourceType schema from the OpenAPI specification
type SupportedResourceType struct {
	Resourcetype interface{} `json:"ResourceType,omitempty"`
	Service interface{} `json:"Service,omitempty"`
}

// ResourceProperty represents the ResourceProperty schema from the OpenAPI specification
type ResourceProperty struct {
	Lastreportedat interface{} `json:"LastReportedAt,omitempty"`
	Name interface{} `json:"Name,omitempty"`
	Data interface{} `json:"Data,omitempty"`
}

// GetViewInput represents the GetViewInput schema from the OpenAPI specification
type GetViewInput struct {
	Viewarn interface{} `json:"ViewArn"`
}

// DeleteViewOutput represents the DeleteViewOutput schema from the OpenAPI specification
type DeleteViewOutput struct {
	Viewarn interface{} `json:"ViewArn,omitempty"`
}

// Document represents the Document schema from the OpenAPI specification
type Document struct {
}

// UntagResourceOutput represents the UntagResourceOutput schema from the OpenAPI specification
type UntagResourceOutput struct {
}

// UpdateIndexTypeInput represents the UpdateIndexTypeInput schema from the OpenAPI specification
type UpdateIndexTypeInput struct {
	Arn interface{} `json:"Arn"`
	TypeField interface{} `json:"Type"`
}

// ListSupportedResourceTypesInput represents the ListSupportedResourceTypesInput schema from the OpenAPI specification
type ListSupportedResourceTypesInput struct {
	Maxresults interface{} `json:"MaxResults,omitempty"`
	Nexttoken interface{} `json:"NextToken,omitempty"`
}

// AssociateDefaultViewOutput represents the AssociateDefaultViewOutput schema from the OpenAPI specification
type AssociateDefaultViewOutput struct {
	Viewarn interface{} `json:"ViewArn,omitempty"`
}

// UpdateViewOutput represents the UpdateViewOutput schema from the OpenAPI specification
type UpdateViewOutput struct {
	View interface{} `json:"View,omitempty"`
}

// DeleteViewInput represents the DeleteViewInput schema from the OpenAPI specification
type DeleteViewInput struct {
	Viewarn interface{} `json:"ViewArn"`
}

// SearchOutput represents the SearchOutput schema from the OpenAPI specification
type SearchOutput struct {
	Nexttoken interface{} `json:"NextToken,omitempty"`
	Resources interface{} `json:"Resources,omitempty"`
	Viewarn interface{} `json:"ViewArn,omitempty"`
	Count interface{} `json:"Count,omitempty"`
}

// BatchGetViewOutput represents the BatchGetViewOutput schema from the OpenAPI specification
type BatchGetViewOutput struct {
	Errors interface{} `json:"Errors,omitempty"`
	Views interface{} `json:"Views,omitempty"`
}

// UntagResourceInput represents the UntagResourceInput schema from the OpenAPI specification
type UntagResourceInput struct {
}

// CreateIndexInput represents the CreateIndexInput schema from the OpenAPI specification
type CreateIndexInput struct {
	Clienttoken interface{} `json:"ClientToken,omitempty"`
	Tags interface{} `json:"Tags,omitempty"`
}

// GetIndexOutput represents the GetIndexOutput schema from the OpenAPI specification
type GetIndexOutput struct {
	Lastupdatedat interface{} `json:"LastUpdatedAt,omitempty"`
	Replicatingfrom interface{} `json:"ReplicatingFrom,omitempty"`
	Replicatingto interface{} `json:"ReplicatingTo,omitempty"`
	State interface{} `json:"State,omitempty"`
	Tags interface{} `json:"Tags,omitempty"`
	TypeField interface{} `json:"Type,omitempty"`
	Arn interface{} `json:"Arn,omitempty"`
	Createdat interface{} `json:"CreatedAt,omitempty"`
}

// GetDefaultViewOutput represents the GetDefaultViewOutput schema from the OpenAPI specification
type GetDefaultViewOutput struct {
	Viewarn interface{} `json:"ViewArn,omitempty"`
}

// ListViewsOutput represents the ListViewsOutput schema from the OpenAPI specification
type ListViewsOutput struct {
	Nexttoken interface{} `json:"NextToken,omitempty"`
	Views interface{} `json:"Views,omitempty"`
}

// Index represents the Index schema from the OpenAPI specification
type Index struct {
	Arn interface{} `json:"Arn,omitempty"`
	Region interface{} `json:"Region,omitempty"`
	TypeField interface{} `json:"Type,omitempty"`
}

// BatchGetViewInput represents the BatchGetViewInput schema from the OpenAPI specification
type BatchGetViewInput struct {
	Viewarns interface{} `json:"ViewArns,omitempty"`
}

// DeleteIndexOutput represents the DeleteIndexOutput schema from the OpenAPI specification
type DeleteIndexOutput struct {
	Lastupdatedat interface{} `json:"LastUpdatedAt,omitempty"`
	State interface{} `json:"State,omitempty"`
	Arn interface{} `json:"Arn,omitempty"`
}

// CreateViewOutput represents the CreateViewOutput schema from the OpenAPI specification
type CreateViewOutput struct {
	View interface{} `json:"View,omitempty"`
}

// TagResourceOutput represents the TagResourceOutput schema from the OpenAPI specification
type TagResourceOutput struct {
}

// Resource represents the Resource schema from the OpenAPI specification
type Resource struct {
	Region interface{} `json:"Region,omitempty"`
	Resourcetype interface{} `json:"ResourceType,omitempty"`
	Service interface{} `json:"Service,omitempty"`
	Arn interface{} `json:"Arn,omitempty"`
	Lastreportedat interface{} `json:"LastReportedAt,omitempty"`
	Owningaccountid interface{} `json:"OwningAccountId,omitempty"`
	Properties interface{} `json:"Properties,omitempty"`
}

// AssociateDefaultViewInput represents the AssociateDefaultViewInput schema from the OpenAPI specification
type AssociateDefaultViewInput struct {
	Viewarn interface{} `json:"ViewArn"`
}

// UpdateIndexTypeOutput represents the UpdateIndexTypeOutput schema from the OpenAPI specification
type UpdateIndexTypeOutput struct {
	Arn interface{} `json:"Arn,omitempty"`
	Lastupdatedat interface{} `json:"LastUpdatedAt,omitempty"`
	State interface{} `json:"State,omitempty"`
	TypeField interface{} `json:"Type,omitempty"`
}

// DeleteIndexInput represents the DeleteIndexInput schema from the OpenAPI specification
type DeleteIndexInput struct {
	Arn interface{} `json:"Arn"`
}

// ListIndexesOutput represents the ListIndexesOutput schema from the OpenAPI specification
type ListIndexesOutput struct {
	Indexes interface{} `json:"Indexes,omitempty"`
	Nexttoken interface{} `json:"NextToken,omitempty"`
}
