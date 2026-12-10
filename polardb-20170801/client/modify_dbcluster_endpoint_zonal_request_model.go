// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyDBClusterEndpointZonalRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAutoAddNewNodes(v string) *ModifyDBClusterEndpointZonalRequest
	GetAutoAddNewNodes() *string
	SetClientToken(v string) *ModifyDBClusterEndpointZonalRequest
	GetClientToken() *string
	SetDBClusterId(v string) *ModifyDBClusterEndpointZonalRequest
	GetDBClusterId() *string
	SetDBEndpointDescription(v string) *ModifyDBClusterEndpointZonalRequest
	GetDBEndpointDescription() *string
	SetDBEndpointId(v string) *ModifyDBClusterEndpointZonalRequest
	GetDBEndpointId() *string
	SetEndpointConfig(v string) *ModifyDBClusterEndpointZonalRequest
	GetEndpointConfig() *string
	SetNodes(v string) *ModifyDBClusterEndpointZonalRequest
	GetNodes() *string
	SetOwnerAccount(v string) *ModifyDBClusterEndpointZonalRequest
	GetOwnerAccount() *string
	SetOwnerId(v int64) *ModifyDBClusterEndpointZonalRequest
	GetOwnerId() *int64
	SetPolarSccTimeoutAction(v string) *ModifyDBClusterEndpointZonalRequest
	GetPolarSccTimeoutAction() *string
	SetPolarSccWaitTimeout(v string) *ModifyDBClusterEndpointZonalRequest
	GetPolarSccWaitTimeout() *string
	SetReadWriteMode(v string) *ModifyDBClusterEndpointZonalRequest
	GetReadWriteMode() *string
	SetResourceOwnerAccount(v string) *ModifyDBClusterEndpointZonalRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *ModifyDBClusterEndpointZonalRequest
	GetResourceOwnerId() *int64
	SetSccMode(v string) *ModifyDBClusterEndpointZonalRequest
	GetSccMode() *string
}

type ModifyDBClusterEndpointZonalRequest struct {
	// Specifies whether to automatically add new nodes to the endpoint. Valid values:
	//
	// - **Enable**: yes
	//
	// - **Disable**: no (default)
	//
	// example:
	//
	// Enable
	AutoAddNewNodes *string `json:"AutoAddNewNodes,omitempty" xml:"AutoAddNewNodes,omitempty"`
	// The client token that is used to ensure the idempotence of the request and prevent duplicate submissions. You can generate the value of this parameter on the client side. The value must be unique across different requests and is case-sensitive. It can contain up to 64 ASCII characters.
	//
	// example:
	//
	// 6000170000591aed949d0f******************
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The ID of the edge cloud cluster. You can call DescribeDBClustersZonal to query the ID. The IDs of common PolarDB clusters returned by DescribeDBClusters are not supported.
	//
	// This parameter is required.
	//
	// example:
	//
	// pc-**************
	DBClusterId *string `json:"DBClusterId,omitempty" xml:"DBClusterId,omitempty"`
	// The name of the endpoint.
	//
	// example:
	//
	// test
	DBEndpointDescription *string `json:"DBEndpointDescription,omitempty" xml:"DBEndpointDescription,omitempty"`
	// The ID of the cluster endpoint.
	//
	// This parameter is required.
	//
	// example:
	//
	// pe-****************
	DBEndpointId *string `json:"DBEndpointId,omitempty" xml:"DBEndpointId,omitempty"`
	// The advanced configurations of the cluster endpoint. The value is in JSON format. You can configure the consistency level, transaction splitting, whether the primary node accepts reads, transaction-level connection pooling.
	//
	// 	- To set the load balancing policy, use the format `{"LoadBalancePolicy":"Load balancing policy"}`. Valid values:
	//
	//     	- **0**: load balancing based on the number of connections (default)
	//
	//     	- **1**: load balancing based on the number of active requests
	//
	// 	- To specify whether the primary node accepts reads, use the format `{"MasterAcceptReads":"Whether the primary node accepts reads"}`. Valid values:
	//
	//     	- **on**: The primary node accepts reads (default).
	//
	//     	- **off**: The primary node does not accept reads.
	//
	// 	- To configure transaction splitting, use the format `{"DistributedTransaction":"Transaction splitting"}`. Valid values:
	//
	//     	- **on**: enables transaction splitting (default)
	//
	//     	- **off**: disables transaction splitting
	//
	// 	- To set the consistency level, use the format `{"ConsistLevel":"Consistency level"}`. Valid values:
	//
	//     	- **0**: eventual consistency (weak)
	//
	//     	- **1**: session consistency (medium) (default)
	//
	//     	- **2**: global consistency (strong)
	//
	// 	- To set the timeout period for global consistency reads, use the format `{"ConsistTimeout":"Timeout period for global consistency reads"}`. Valid values: 0 to 60000. Default value: 20. Unit: milliseconds.
	//
	// 	- To set the timeout period for session consistency reads, use the format `{"ConsistSessionTimeout":"Timeout period for session consistency reads"}`. Valid values: 0 to 60000. Default value: 0. Unit: milliseconds.
	//
	// 	- To set the timeout action for global (or session) consistency reads, use the format `{"ConsistTimeoutAction":"Timeout action for global consistency reads"}`. Valid values:
	//
	//     	- **0**: forwards read requests to the primary node (default).
	//
	//     	- **1**: The proxy returns the error message "wait replication complete timeout, please retry" to the application.
	//
	// 	- To configure the connection pool, use the format `{"ConnectionPersist":"Connection pool"}`. Valid values:
	//
	//     	- **off**: disables the connection pool (default)
	//
	//     	- **Session**: enables the session-level connection pool
	//
	//     	- **Transaction**: enables the transaction-level connection pool
	//
	// 	- To configure parallel query, use the format `{"MaxParallelDegree":"Parallel query"}`. Valid values:
	//
	//     	- **on**: enables parallel query
	//
	//     	- **off**: disables parallel query (default)
	//
	// 	- To configure automatic request distribution among row offload reads from primary nodes, use the format `{"EnableHtapImci":"Automatic request distribution among row offload reads from primary nodes"}`. Valid values:
	//
	//     	- **on**: enables automatic request distribution among row offload reads from primary nodes
	//
	//     	- **off**: disables automatic request distribution among row offload reads from primary nodes (default)
	//
	//
	// 	- To specify whether to enable overload protection, use the format `{"EnableOverloadThrottle":"Whether to enable overload protection"}`. Valid values:
	//
	//     	- **on**: enables overload protection
	//
	//     	- **off**: disables overload protection (default)
	//
	// > 	- You can configure transaction splitting, whether the primary node accepts reads, connection pooling, and overload protection only when the read/write mode of the PolarDB for MySQL cluster endpoint is set to **read and write (automatic read/write splitting)**.
	//
	// > 	- When the read/write mode of the PolarDB for MySQL cluster endpoint is set to **read-only**, both **load balancing based on the number of connections*	- and **load balancing based on the number of active requests*	- are supported. When the read/write mode is set to **read and write (automatic read/write splitting)**, only **load balancing based on the number of active requests*	- is supported.
	//
	// > 	- You can configure automatic request distribution among row offload reads from primary nodes when the read/write mode of the PolarDB for MySQL cluster endpoint is set to **read and write (automatic read/write splitting)**, or when the read/write mode is set to **read-only*	- and the load balancing policy is set to **load balancing based on the number of active requests**.
	//
	// > 	- Only PolarDB for MySQL supports setting the consistency level to global consistency.
	//
	// > 	- If **ReadWriteMode*	- is set to **ReadOnly**, the consistency level can only be set to **0**.
	//
	// > 	- You can configure the consistency level, transaction splitting, whether the primary node accepts reads, transaction-level connection pooling at the same time. Example: `{"ConsistLevel":"1","DistributedTransaction":"on","ConnectionPersist":"Session","MasterAcceptReads":"on"}`.
	//
	// > 	- The configuration of transaction splitting is restricted by the consistency level. For example, if the consistency level is set to **0**, transaction splitting cannot be enabled. If the consistency level is set to **1*	- or **2**, transaction splitting can be enabled.
	//
	// example:
	//
	// {\"DistributedTransaction\":\"off\",\"ConsistLevel\":\"0\",\"LoadBalanceStrategy\":\"load\",\"MasterAcceptReads\":\"on\"}
	EndpointConfig *string `json:"EndpointConfig,omitempty" xml:"EndpointConfig,omitempty"`
	// The read-only nodes that you want to add to the endpoint. Separate multiple node IDs with commas (,). Default value: the original nodes.
	//
	// > 	- For PolarDB for MySQL, you must specify node IDs.
	//
	// > 	- For PolarDB for PostgreSQL and PolarDB for PostgreSQL (Compatible with Oracle), you must specify node role names, such as `Writer,Reader1,Reader2`.
	//
	// > 	- If **ReadWriteMode*	- is set to **ReadOnly**, you can add only one node. However, if this node fails, the endpoint may be unavailable for up to 1 hour. Do not use this configuration in production environments. Select at least two nodes to improve availability.
	//
	// > 	- If **ReadWriteMode*	- is set to **ReadWrite**, select at least two nodes.
	//
	//     	- For PolarDB for MySQL, you can select any two nodes. If both nodes are read-only nodes, write requests are forwarded to the primary node.
	//
	//     	- For PolarDB for PostgreSQL and PolarDB for PostgreSQL (Compatible with Oracle), the primary node must be included.
	//
	// example:
	//
	// pi-**************,pi-*************
	Nodes        *string `json:"Nodes,omitempty" xml:"Nodes,omitempty"`
	OwnerAccount *string `json:"OwnerAccount,omitempty" xml:"OwnerAccount,omitempty"`
	OwnerId      *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// The timeout policy for global consistency. Valid values:
	//
	// - **0**: sends the request to the primary node.
	//
	// - **2**: degrades upon timeout. If a global consistency read times out, the query is automatically downgraded to regular requests, and the client does not receive an error message.
	//
	// example:
	//
	// 0
	PolarSccTimeoutAction *string `json:"PolarSccTimeoutAction,omitempty" xml:"PolarSccTimeoutAction,omitempty"`
	// The timeout period for global consistency.
	//
	// example:
	//
	// 100
	PolarSccWaitTimeout *string `json:"PolarSccWaitTimeout,omitempty" xml:"PolarSccWaitTimeout,omitempty"`
	// The read/write mode. Valid values:
	//
	// - **ReadWrite**: read and write (automatic read/write splitting)
	//
	// - **ReadOnly**: read-only
	//
	// example:
	//
	// ReadWrite
	ReadWriteMode        *string `json:"ReadWriteMode,omitempty" xml:"ReadWriteMode,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// Specifies whether to enable the global consistency (high-performance mode) feature for the node. Valid values: on (enable) and off (disable).
	//
	// example:
	//
	// off
	SccMode *string `json:"SccMode,omitempty" xml:"SccMode,omitempty"`
}

func (s ModifyDBClusterEndpointZonalRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyDBClusterEndpointZonalRequest) GoString() string {
	return s.String()
}

func (s *ModifyDBClusterEndpointZonalRequest) GetAutoAddNewNodes() *string {
	return s.AutoAddNewNodes
}

func (s *ModifyDBClusterEndpointZonalRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *ModifyDBClusterEndpointZonalRequest) GetDBClusterId() *string {
	return s.DBClusterId
}

func (s *ModifyDBClusterEndpointZonalRequest) GetDBEndpointDescription() *string {
	return s.DBEndpointDescription
}

func (s *ModifyDBClusterEndpointZonalRequest) GetDBEndpointId() *string {
	return s.DBEndpointId
}

func (s *ModifyDBClusterEndpointZonalRequest) GetEndpointConfig() *string {
	return s.EndpointConfig
}

func (s *ModifyDBClusterEndpointZonalRequest) GetNodes() *string {
	return s.Nodes
}

func (s *ModifyDBClusterEndpointZonalRequest) GetOwnerAccount() *string {
	return s.OwnerAccount
}

func (s *ModifyDBClusterEndpointZonalRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *ModifyDBClusterEndpointZonalRequest) GetPolarSccTimeoutAction() *string {
	return s.PolarSccTimeoutAction
}

func (s *ModifyDBClusterEndpointZonalRequest) GetPolarSccWaitTimeout() *string {
	return s.PolarSccWaitTimeout
}

func (s *ModifyDBClusterEndpointZonalRequest) GetReadWriteMode() *string {
	return s.ReadWriteMode
}

func (s *ModifyDBClusterEndpointZonalRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *ModifyDBClusterEndpointZonalRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *ModifyDBClusterEndpointZonalRequest) GetSccMode() *string {
	return s.SccMode
}

func (s *ModifyDBClusterEndpointZonalRequest) SetAutoAddNewNodes(v string) *ModifyDBClusterEndpointZonalRequest {
	s.AutoAddNewNodes = &v
	return s
}

func (s *ModifyDBClusterEndpointZonalRequest) SetClientToken(v string) *ModifyDBClusterEndpointZonalRequest {
	s.ClientToken = &v
	return s
}

func (s *ModifyDBClusterEndpointZonalRequest) SetDBClusterId(v string) *ModifyDBClusterEndpointZonalRequest {
	s.DBClusterId = &v
	return s
}

func (s *ModifyDBClusterEndpointZonalRequest) SetDBEndpointDescription(v string) *ModifyDBClusterEndpointZonalRequest {
	s.DBEndpointDescription = &v
	return s
}

func (s *ModifyDBClusterEndpointZonalRequest) SetDBEndpointId(v string) *ModifyDBClusterEndpointZonalRequest {
	s.DBEndpointId = &v
	return s
}

func (s *ModifyDBClusterEndpointZonalRequest) SetEndpointConfig(v string) *ModifyDBClusterEndpointZonalRequest {
	s.EndpointConfig = &v
	return s
}

func (s *ModifyDBClusterEndpointZonalRequest) SetNodes(v string) *ModifyDBClusterEndpointZonalRequest {
	s.Nodes = &v
	return s
}

func (s *ModifyDBClusterEndpointZonalRequest) SetOwnerAccount(v string) *ModifyDBClusterEndpointZonalRequest {
	s.OwnerAccount = &v
	return s
}

func (s *ModifyDBClusterEndpointZonalRequest) SetOwnerId(v int64) *ModifyDBClusterEndpointZonalRequest {
	s.OwnerId = &v
	return s
}

func (s *ModifyDBClusterEndpointZonalRequest) SetPolarSccTimeoutAction(v string) *ModifyDBClusterEndpointZonalRequest {
	s.PolarSccTimeoutAction = &v
	return s
}

func (s *ModifyDBClusterEndpointZonalRequest) SetPolarSccWaitTimeout(v string) *ModifyDBClusterEndpointZonalRequest {
	s.PolarSccWaitTimeout = &v
	return s
}

func (s *ModifyDBClusterEndpointZonalRequest) SetReadWriteMode(v string) *ModifyDBClusterEndpointZonalRequest {
	s.ReadWriteMode = &v
	return s
}

func (s *ModifyDBClusterEndpointZonalRequest) SetResourceOwnerAccount(v string) *ModifyDBClusterEndpointZonalRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *ModifyDBClusterEndpointZonalRequest) SetResourceOwnerId(v int64) *ModifyDBClusterEndpointZonalRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *ModifyDBClusterEndpointZonalRequest) SetSccMode(v string) *ModifyDBClusterEndpointZonalRequest {
	s.SccMode = &v
	return s
}

func (s *ModifyDBClusterEndpointZonalRequest) Validate() error {
	return dara.Validate(s)
}
