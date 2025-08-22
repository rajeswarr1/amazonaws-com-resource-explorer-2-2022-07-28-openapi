package main

import (
	"github.com/aws-resource-explorer/mcp-server/config"
	"github.com/aws-resource-explorer/mcp-server/models"
	tools_associatedefaultview "github.com/aws-resource-explorer/mcp-server/tools/associatedefaultview"
	tools_listindexes "github.com/aws-resource-explorer/mcp-server/tools/listindexes"
	tools_tags "github.com/aws-resource-explorer/mcp-server/tools/tags"
	tools_getview "github.com/aws-resource-explorer/mcp-server/tools/getview"
	tools_listsupportedresourcetypes "github.com/aws-resource-explorer/mcp-server/tools/listsupportedresourcetypes"
	tools_deleteindex "github.com/aws-resource-explorer/mcp-server/tools/deleteindex"
	tools_deleteview "github.com/aws-resource-explorer/mcp-server/tools/deleteview"
	tools_listviews "github.com/aws-resource-explorer/mcp-server/tools/listviews"
	tools_updateindextype "github.com/aws-resource-explorer/mcp-server/tools/updateindextype"
	tools_batchgetview "github.com/aws-resource-explorer/mcp-server/tools/batchgetview"
	tools_getdefaultview "github.com/aws-resource-explorer/mcp-server/tools/getdefaultview"
	tools_search "github.com/aws-resource-explorer/mcp-server/tools/search"
	tools_disassociatedefaultview "github.com/aws-resource-explorer/mcp-server/tools/disassociatedefaultview"
	tools_getindex "github.com/aws-resource-explorer/mcp-server/tools/getindex"
	tools_createview "github.com/aws-resource-explorer/mcp-server/tools/createview"
	tools_updateview "github.com/aws-resource-explorer/mcp-server/tools/updateview"
	tools_createindex "github.com/aws-resource-explorer/mcp-server/tools/createindex"
)

func GetAll(cfg *config.APIConfig) []models.Tool {
	return []models.Tool{
		tools_associatedefaultview.CreateAssociatedefaultviewTool(cfg),
		tools_listindexes.CreateListindexesTool(cfg),
		tools_tags.CreateUntagresourceTool(cfg),
		tools_getview.CreateGetviewTool(cfg),
		tools_listsupportedresourcetypes.CreateListsupportedresourcetypesTool(cfg),
		tools_deleteindex.CreateDeleteindexTool(cfg),
		tools_deleteview.CreateDeleteviewTool(cfg),
		tools_listviews.CreateListviewsTool(cfg),
		tools_updateindextype.CreateUpdateindextypeTool(cfg),
		tools_batchgetview.CreateBatchgetviewTool(cfg),
		tools_getdefaultview.CreateGetdefaultviewTool(cfg),
		tools_search.CreateSearchTool(cfg),
		tools_disassociatedefaultview.CreateDisassociatedefaultviewTool(cfg),
		tools_getindex.CreateGetindexTool(cfg),
		tools_createview.CreateCreateviewTool(cfg),
		tools_updateview.CreateUpdateviewTool(cfg),
		tools_createindex.CreateCreateindexTool(cfg),
		tools_tags.CreateListtagsforresourceTool(cfg),
		tools_tags.CreateTagresourceTool(cfg),
	}
}
