// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryDataAnalysisGraphRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDatasourceId(v string) *QueryDataAnalysisGraphRequest
	GetDatasourceId() *string
	SetDatasourceName(v string) *QueryDataAnalysisGraphRequest
	GetDatasourceName() *string
	SetDatasourceType(v string) *QueryDataAnalysisGraphRequest
	GetDatasourceType() *string
	SetDirection(v string) *QueryDataAnalysisGraphRequest
	GetDirection() *string
	SetDomain(v string) *QueryDataAnalysisGraphRequest
	GetDomain() *string
	SetDomainRootsOnly(v bool) *QueryDataAnalysisGraphRequest
	GetDomainRootsOnly() *bool
	SetHops(v int32) *QueryDataAnalysisGraphRequest
	GetHops() *int32
	SetKey(v string) *QueryDataAnalysisGraphRequest
	GetKey() *string
	SetLabel(v string) *QueryDataAnalysisGraphRequest
	GetLabel() *string
	SetLimit(v int32) *QueryDataAnalysisGraphRequest
	GetLimit() *int32
	SetMatchMode(v string) *QueryDataAnalysisGraphRequest
	GetMatchMode() *string
	SetMaxEdges(v int32) *QueryDataAnalysisGraphRequest
	GetMaxEdges() *int32
	SetMaxNodes(v int32) *QueryDataAnalysisGraphRequest
	GetMaxNodes() *int32
	SetMaxTaskRoots(v int32) *QueryDataAnalysisGraphRequest
	GetMaxTaskRoots() *int32
	SetOperation(v string) *QueryDataAnalysisGraphRequest
	GetOperation() *string
	SetPage(v int32) *QueryDataAnalysisGraphRequest
	GetPage() *int32
	SetQuery(v string) *QueryDataAnalysisGraphRequest
	GetQuery() *string
	SetRelationType(v string) *QueryDataAnalysisGraphRequest
	GetRelationType() *string
	SetScope(v []*string) *QueryDataAnalysisGraphRequest
	GetScope() []*string
	SetSize(v int32) *QueryDataAnalysisGraphRequest
	GetSize() *int32
	SetSkeleton(v bool) *QueryDataAnalysisGraphRequest
	GetSkeleton() *bool
	SetSourceKey(v string) *QueryDataAnalysisGraphRequest
	GetSourceKey() *string
	SetTargetKey(v string) *QueryDataAnalysisGraphRequest
	GetTargetKey() *string
	SetTaskRoots(v bool) *QueryDataAnalysisGraphRequest
	GetTaskRoots() *bool
	SetUsageFilter(v bool) *QueryDataAnalysisGraphRequest
	GetUsageFilter() *bool
	SetView(v string) *QueryDataAnalysisGraphRequest
	GetView() *string
	SetZone(v string) *QueryDataAnalysisGraphRequest
	GetZone() *string
	SetZoneMode(v string) *QueryDataAnalysisGraphRequest
	GetZoneMode() *string
}

type QueryDataAnalysisGraphRequest struct {
	// The data source ID. The value must be 1 to 256 characters in length. This parameter is required for full graph queries. For incremental operations, only the global and datasources operations support this parameter.
	//
	// example:
	//
	// ds-01J5ZKQ8M7N2P4R6
	DatasourceId *string `json:"datasourceId,omitempty" xml:"datasourceId,omitempty"`
	// The data source name filter. The value can be up to 500 characters in length. This parameter is used for the datasources operation.
	//
	// example:
	//
	// Sales data source
	DatasourceName *string `json:"datasourceName,omitempty" xml:"datasourceName,omitempty"`
	// The data source type filter. The value can be up to 128 characters in length. This parameter is used for the datasources operation.
	//
	// example:
	//
	// maxcompute
	DatasourceType *string `json:"datasourceType,omitempty" xml:"datasourceType,omitempty"`
	// The expansion direction. Valid values: in (inbound edge), out (outbound edge, default value), up (upward), and down (downward). This parameter is used for the expandLayer operation.
	//
	// example:
	//
	// out
	Direction *string `json:"direction,omitempty" xml:"direction,omitempty"`
	// The business domain name. The value can be up to 500 characters in length. This parameter is required for the domain operation.
	//
	// example:
	//
	// Sales domain
	Domain *string `json:"domain,omitempty" xml:"domain,omitempty"`
	// Specifies whether to return only the root nodes of the business domain. Valid values: true and false. The default value for full graph queries is false.
	DomainRootsOnly *bool `json:"domainRootsOnly,omitempty" xml:"domainRootsOnly,omitempty"`
	// The number of hops for subgraph expansion. Valid values: 1 to 3. Default value: 1. This parameter is used for the searchSubgraph operation.
	//
	// example:
	//
	// 1
	Hops *int32 `json:"hops,omitempty" xml:"hops,omitempty"`
	// The node key. The value can be up to 2,000 characters in length. This parameter is required for the node, crossGraph, expandNode, and expandLayer operations.
	//
	// example:
	//
	// metadata/odps_project/sales_orders
	Key *string `json:"key,omitempty" xml:"key,omitempty"`
	// The node label filter. The value must be 1 to 128 characters in length. This parameter is used for the expandNode operation.
	//
	// example:
	//
	// table
	Label *string `json:"label,omitempty" xml:"label,omitempty"`
	// The maximum number of entries to return. Valid values: 1 to 2000. The limit varies by operation: the maximum value for the search operation is 100 (default value: 100), the maximum value for the searchSubgraph operation is 200 (default value: 100), the maximum value for the crossGraph operation is 500 (default value: 500), and the default value for the expandNode and expandLayer operations is 500.
	//
	// example:
	//
	// 100
	Limit *int32 `json:"limit,omitempty" xml:"limit,omitempty"`
	// The match mode. Valid values: exact (exact match, default value) and fuzzy (fuzzy match). This parameter is used for the searchSubgraph operation.
	//
	// example:
	//
	// exact
	MatchMode *string `json:"matchMode,omitempty" xml:"matchMode,omitempty"`
	// The maximum number of edges to return. Valid values: 1 to 20000. The default value for full graph queries is 3000.
	//
	// example:
	//
	// 3000
	MaxEdges *int32 `json:"maxEdges,omitempty" xml:"maxEdges,omitempty"`
	// The maximum number of nodes to return. Valid values: 1 to 50000. The default value for full graph queries is 800. For the domain operation, the maximum value is 2000, and the default value is 1000.
	//
	// example:
	//
	// 800
	MaxNodes *int32 `json:"maxNodes,omitempty" xml:"maxNodes,omitempty"`
	// The maximum number of task root nodes. Valid values: 0 to 200. Default value: 40.
	//
	// example:
	//
	// 40
	MaxTaskRoots *int32 `json:"maxTaskRoots,omitempty" xml:"maxTaskRoots,omitempty"`
	// The type of the incremental graph operation. Valid values: global (global graph), domain (business domain graph), expandNode (expand node), expandLayer (expand by layer), search (search node), searchSubgraph (search subgraph), node (node details), crossGraph (cross-graph association), edge (edge details), schema (graph schema), domains (business domain list), and datasources (data source directory). If this parameter is not specified, the request is processed as a full graph query.
	//
	// example:
	//
	// search
	Operation *string `json:"operation,omitempty" xml:"operation,omitempty"`
	// The page number. Valid values: 1 to 10000. Default value: 1. This parameter is used for the datasources operation.
	//
	// example:
	//
	// 1
	Page *int32 `json:"page,omitempty" xml:"page,omitempty"`
	// The search keyword. The value can be up to 500 characters in length. This parameter is required for the search and searchSubgraph operations.
	//
	// example:
	//
	// Sales order
	Query *string `json:"query,omitempty" xml:"query,omitempty"`
	// The relationship type. The value can be up to 128 characters in length. It must start with a letter and can contain letters, digits, and underscores. This parameter is required for the edge operation.
	//
	// example:
	//
	// REFERENCES
	RelationType *string `json:"relationType,omitempty" xml:"relationType,omitempty"`
	// The search partition scope. Valid values: metadata (metadata), trace (trace), and knowledge (knowledge). You can specify up to three items. This parameter is used for the searchSubgraph operation. If this parameter is not specified, all partitions are used by default for the own view, and the metadata partition is used by default for the global view.
	Scope []*string `json:"scope,omitempty" xml:"scope,omitempty" type:"Repeated"`
	// The number of entries per page. Valid values: 1 to 1000. Default value: 100. This parameter is used for the datasources operation.
	//
	// example:
	//
	// 100
	Size *int32 `json:"size,omitempty" xml:"size,omitempty"`
	// Specifies whether to return only the skeleton graph. Valid values: true and false. The default value for full graph queries is false.
	Skeleton *bool `json:"skeleton,omitempty" xml:"skeleton,omitempty"`
	// The source node key of the edge. The value can be up to 2,000 characters in length. This parameter is required for the edge operation.
	//
	// example:
	//
	// metadata/odps_project/sales_orders
	SourceKey *string `json:"sourceKey,omitempty" xml:"sourceKey,omitempty"`
	// The target node key of the edge. The value can be up to 2,000 characters in length. This parameter is required for the edge operation.
	//
	// example:
	//
	// metadata/odps_project/customers
	TargetKey *string `json:"targetKey,omitempty" xml:"targetKey,omitempty"`
	// Specifies whether to return the task root nodes. Valid values: true and false. The default value for full graph queries is true.
	TaskRoots *bool `json:"taskRoots,omitempty" xml:"taskRoots,omitempty"`
	// Specifies whether to enable usage filtering. Valid values: true and false. This parameter is used for the global operation.
	UsageFilter *bool `json:"usageFilter,omitempty" xml:"usageFilter,omitempty"`
	// The visible scope of the graph. Valid values: global (global view, default value) and own (graph visible only to the current account).
	//
	// example:
	//
	// global
	View *string `json:"view,omitempty" xml:"view,omitempty"`
	// The partition filter. Valid values: metadata (metadata), trace (trace), and knowledge (knowledge). This parameter is used for the expandNode operation.
	//
	// example:
	//
	// metadata
	Zone *string `json:"zone,omitempty" xml:"zone,omitempty"`
	// The partition mode. Valid values: all (all partitions, default value), metadata (metadata), trace (trace), and knowledge (knowledge). This parameter is used for full graph queries and the global operation.
	//
	// example:
	//
	// all
	ZoneMode *string `json:"zoneMode,omitempty" xml:"zoneMode,omitempty"`
}

func (s QueryDataAnalysisGraphRequest) String() string {
	return dara.Prettify(s)
}

func (s QueryDataAnalysisGraphRequest) GoString() string {
	return s.String()
}

func (s *QueryDataAnalysisGraphRequest) GetDatasourceId() *string {
	return s.DatasourceId
}

func (s *QueryDataAnalysisGraphRequest) GetDatasourceName() *string {
	return s.DatasourceName
}

func (s *QueryDataAnalysisGraphRequest) GetDatasourceType() *string {
	return s.DatasourceType
}

func (s *QueryDataAnalysisGraphRequest) GetDirection() *string {
	return s.Direction
}

func (s *QueryDataAnalysisGraphRequest) GetDomain() *string {
	return s.Domain
}

func (s *QueryDataAnalysisGraphRequest) GetDomainRootsOnly() *bool {
	return s.DomainRootsOnly
}

func (s *QueryDataAnalysisGraphRequest) GetHops() *int32 {
	return s.Hops
}

func (s *QueryDataAnalysisGraphRequest) GetKey() *string {
	return s.Key
}

func (s *QueryDataAnalysisGraphRequest) GetLabel() *string {
	return s.Label
}

func (s *QueryDataAnalysisGraphRequest) GetLimit() *int32 {
	return s.Limit
}

func (s *QueryDataAnalysisGraphRequest) GetMatchMode() *string {
	return s.MatchMode
}

func (s *QueryDataAnalysisGraphRequest) GetMaxEdges() *int32 {
	return s.MaxEdges
}

func (s *QueryDataAnalysisGraphRequest) GetMaxNodes() *int32 {
	return s.MaxNodes
}

func (s *QueryDataAnalysisGraphRequest) GetMaxTaskRoots() *int32 {
	return s.MaxTaskRoots
}

func (s *QueryDataAnalysisGraphRequest) GetOperation() *string {
	return s.Operation
}

func (s *QueryDataAnalysisGraphRequest) GetPage() *int32 {
	return s.Page
}

func (s *QueryDataAnalysisGraphRequest) GetQuery() *string {
	return s.Query
}

func (s *QueryDataAnalysisGraphRequest) GetRelationType() *string {
	return s.RelationType
}

func (s *QueryDataAnalysisGraphRequest) GetScope() []*string {
	return s.Scope
}

func (s *QueryDataAnalysisGraphRequest) GetSize() *int32 {
	return s.Size
}

func (s *QueryDataAnalysisGraphRequest) GetSkeleton() *bool {
	return s.Skeleton
}

func (s *QueryDataAnalysisGraphRequest) GetSourceKey() *string {
	return s.SourceKey
}

func (s *QueryDataAnalysisGraphRequest) GetTargetKey() *string {
	return s.TargetKey
}

func (s *QueryDataAnalysisGraphRequest) GetTaskRoots() *bool {
	return s.TaskRoots
}

func (s *QueryDataAnalysisGraphRequest) GetUsageFilter() *bool {
	return s.UsageFilter
}

func (s *QueryDataAnalysisGraphRequest) GetView() *string {
	return s.View
}

func (s *QueryDataAnalysisGraphRequest) GetZone() *string {
	return s.Zone
}

func (s *QueryDataAnalysisGraphRequest) GetZoneMode() *string {
	return s.ZoneMode
}

func (s *QueryDataAnalysisGraphRequest) SetDatasourceId(v string) *QueryDataAnalysisGraphRequest {
	s.DatasourceId = &v
	return s
}

func (s *QueryDataAnalysisGraphRequest) SetDatasourceName(v string) *QueryDataAnalysisGraphRequest {
	s.DatasourceName = &v
	return s
}

func (s *QueryDataAnalysisGraphRequest) SetDatasourceType(v string) *QueryDataAnalysisGraphRequest {
	s.DatasourceType = &v
	return s
}

func (s *QueryDataAnalysisGraphRequest) SetDirection(v string) *QueryDataAnalysisGraphRequest {
	s.Direction = &v
	return s
}

func (s *QueryDataAnalysisGraphRequest) SetDomain(v string) *QueryDataAnalysisGraphRequest {
	s.Domain = &v
	return s
}

func (s *QueryDataAnalysisGraphRequest) SetDomainRootsOnly(v bool) *QueryDataAnalysisGraphRequest {
	s.DomainRootsOnly = &v
	return s
}

func (s *QueryDataAnalysisGraphRequest) SetHops(v int32) *QueryDataAnalysisGraphRequest {
	s.Hops = &v
	return s
}

func (s *QueryDataAnalysisGraphRequest) SetKey(v string) *QueryDataAnalysisGraphRequest {
	s.Key = &v
	return s
}

func (s *QueryDataAnalysisGraphRequest) SetLabel(v string) *QueryDataAnalysisGraphRequest {
	s.Label = &v
	return s
}

func (s *QueryDataAnalysisGraphRequest) SetLimit(v int32) *QueryDataAnalysisGraphRequest {
	s.Limit = &v
	return s
}

func (s *QueryDataAnalysisGraphRequest) SetMatchMode(v string) *QueryDataAnalysisGraphRequest {
	s.MatchMode = &v
	return s
}

func (s *QueryDataAnalysisGraphRequest) SetMaxEdges(v int32) *QueryDataAnalysisGraphRequest {
	s.MaxEdges = &v
	return s
}

func (s *QueryDataAnalysisGraphRequest) SetMaxNodes(v int32) *QueryDataAnalysisGraphRequest {
	s.MaxNodes = &v
	return s
}

func (s *QueryDataAnalysisGraphRequest) SetMaxTaskRoots(v int32) *QueryDataAnalysisGraphRequest {
	s.MaxTaskRoots = &v
	return s
}

func (s *QueryDataAnalysisGraphRequest) SetOperation(v string) *QueryDataAnalysisGraphRequest {
	s.Operation = &v
	return s
}

func (s *QueryDataAnalysisGraphRequest) SetPage(v int32) *QueryDataAnalysisGraphRequest {
	s.Page = &v
	return s
}

func (s *QueryDataAnalysisGraphRequest) SetQuery(v string) *QueryDataAnalysisGraphRequest {
	s.Query = &v
	return s
}

func (s *QueryDataAnalysisGraphRequest) SetRelationType(v string) *QueryDataAnalysisGraphRequest {
	s.RelationType = &v
	return s
}

func (s *QueryDataAnalysisGraphRequest) SetScope(v []*string) *QueryDataAnalysisGraphRequest {
	s.Scope = v
	return s
}

func (s *QueryDataAnalysisGraphRequest) SetSize(v int32) *QueryDataAnalysisGraphRequest {
	s.Size = &v
	return s
}

func (s *QueryDataAnalysisGraphRequest) SetSkeleton(v bool) *QueryDataAnalysisGraphRequest {
	s.Skeleton = &v
	return s
}

func (s *QueryDataAnalysisGraphRequest) SetSourceKey(v string) *QueryDataAnalysisGraphRequest {
	s.SourceKey = &v
	return s
}

func (s *QueryDataAnalysisGraphRequest) SetTargetKey(v string) *QueryDataAnalysisGraphRequest {
	s.TargetKey = &v
	return s
}

func (s *QueryDataAnalysisGraphRequest) SetTaskRoots(v bool) *QueryDataAnalysisGraphRequest {
	s.TaskRoots = &v
	return s
}

func (s *QueryDataAnalysisGraphRequest) SetUsageFilter(v bool) *QueryDataAnalysisGraphRequest {
	s.UsageFilter = &v
	return s
}

func (s *QueryDataAnalysisGraphRequest) SetView(v string) *QueryDataAnalysisGraphRequest {
	s.View = &v
	return s
}

func (s *QueryDataAnalysisGraphRequest) SetZone(v string) *QueryDataAnalysisGraphRequest {
	s.Zone = &v
	return s
}

func (s *QueryDataAnalysisGraphRequest) SetZoneMode(v string) *QueryDataAnalysisGraphRequest {
	s.ZoneMode = &v
	return s
}

func (s *QueryDataAnalysisGraphRequest) Validate() error {
	return dara.Validate(s)
}
