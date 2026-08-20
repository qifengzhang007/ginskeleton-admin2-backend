package wf_ctrl

import (
	"ginskeleton/app/global/consts"
	"ginskeleton/app/model/wf"
	"ginskeleton/app/utils/response"

	"github.com/gin-gonic/gin"
)

func Debug(ctx *gin.Context) {

	designItem := wf.CreateWfDesignInfoFactory("").One(11)

	graph, eleEvent, _ := wf.GetWfDesignGraphAndEleEventAllData(designItem.WfGraph, designItem.WfNodeSet)

	response.Success(ctx, consts.CurdStatusOkMsg, gin.H{"count": 2, "graph": graph, "eleEcent": eleEvent})

}
