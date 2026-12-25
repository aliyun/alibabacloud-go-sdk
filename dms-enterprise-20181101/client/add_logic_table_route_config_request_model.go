// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddLogicTableRouteConfigRequest interface {
	dara.Model
	String() string
	GoString() string
	SetRouteExpr(v string) *AddLogicTableRouteConfigRequest
	GetRouteExpr() *string
	SetRouteKey(v string) *AddLogicTableRouteConfigRequest
	GetRouteKey() *string
	SetTableId(v int64) *AddLogicTableRouteConfigRequest
	GetTableId() *int64
	SetTid(v int64) *AddLogicTableRouteConfigRequest
	GetTid() *int64
}

type AddLogicTableRouteConfigRequest struct {
	// The expression of the routing algorithm. You can refer to the DMS documentation to configure the routing algorithm expression. For more information, see [Routing algorithm configuration](https://help.aliyun.com/document_detail/107594.html).
	//
	// This parameter is required.
	//
	// example:
	//
	// #id#%16
	RouteExpr *string `json:"RouteExpr,omitempty" xml:"RouteExpr,omitempty"`
	// The unique key of the routing algorithm.
	//
	// > - You can define a custom route algorithm unique key without any format constraints.
	//
	// > - The unique keys of routing algorithm configurations under the same logical table must be unique.
	//
	// This parameter is required.
	//
	// example:
	//
	// id-hash-mod16
	RouteKey *string `json:"RouteKey,omitempty" xml:"RouteKey,omitempty"`
	// The ID of the table in the logical database. You can call the [ListLogicTables](https://help.aliyun.com/document_detail/141875.html) operation to obtain the value of this parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// 4****
	TableId *int64 `json:"TableId,omitempty" xml:"TableId,omitempty"`
	// The tenant ID. You can call the [GetUserActiveTenant](https://help.aliyun.com/document_detail/198073.html) operation to obtain the value of this parameter.
	//
	// example:
	//
	// 4***
	Tid *int64 `json:"Tid,omitempty" xml:"Tid,omitempty"`
}

func (s AddLogicTableRouteConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s AddLogicTableRouteConfigRequest) GoString() string {
	return s.String()
}

func (s *AddLogicTableRouteConfigRequest) GetRouteExpr() *string {
	return s.RouteExpr
}

func (s *AddLogicTableRouteConfigRequest) GetRouteKey() *string {
	return s.RouteKey
}

func (s *AddLogicTableRouteConfigRequest) GetTableId() *int64 {
	return s.TableId
}

func (s *AddLogicTableRouteConfigRequest) GetTid() *int64 {
	return s.Tid
}

func (s *AddLogicTableRouteConfigRequest) SetRouteExpr(v string) *AddLogicTableRouteConfigRequest {
	s.RouteExpr = &v
	return s
}

func (s *AddLogicTableRouteConfigRequest) SetRouteKey(v string) *AddLogicTableRouteConfigRequest {
	s.RouteKey = &v
	return s
}

func (s *AddLogicTableRouteConfigRequest) SetTableId(v int64) *AddLogicTableRouteConfigRequest {
	s.TableId = &v
	return s
}

func (s *AddLogicTableRouteConfigRequest) SetTid(v int64) *AddLogicTableRouteConfigRequest {
	s.Tid = &v
	return s
}

func (s *AddLogicTableRouteConfigRequest) Validate() error {
	return dara.Validate(s)
}
