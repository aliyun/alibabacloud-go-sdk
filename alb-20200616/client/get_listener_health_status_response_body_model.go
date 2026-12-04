// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetListenerHealthStatusResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetListenerHealthStatus(v []*GetListenerHealthStatusResponseBodyListenerHealthStatus) *GetListenerHealthStatusResponseBody
	GetListenerHealthStatus() []*GetListenerHealthStatusResponseBodyListenerHealthStatus
	SetNextToken(v string) *GetListenerHealthStatusResponseBody
	GetNextToken() *string
	SetRequestId(v string) *GetListenerHealthStatusResponseBody
	GetRequestId() *string
	SetRuleHealthStatus(v []*GetListenerHealthStatusResponseBodyRuleHealthStatus) *GetListenerHealthStatusResponseBody
	GetRuleHealthStatus() []*GetListenerHealthStatusResponseBodyRuleHealthStatus
}

type GetListenerHealthStatusResponseBody struct {
	// The health check status list of server groups associated with the listener.
	ListenerHealthStatus []*GetListenerHealthStatusResponseBodyListenerHealthStatus `json:"ListenerHealthStatus,omitempty" xml:"ListenerHealthStatus,omitempty" type:"Repeated"`
	// Indicates whether a next query token exists. Valid values:
	//
	// - If **NextToken*	- is empty, no next query exists.
	//
	// - If **NextToken*	- is returned, the value indicates the token for the next query.
	//
	// example:
	//
	// FFmyTO70tTpLG6I3FmYAXGKPd****
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The request ID.
	//
	// example:
	//
	// CEF72CEB-54B6-4AE8-B225-F876F******
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The health status list of forwarding rules.
	RuleHealthStatus []*GetListenerHealthStatusResponseBodyRuleHealthStatus `json:"RuleHealthStatus,omitempty" xml:"RuleHealthStatus,omitempty" type:"Repeated"`
}

func (s GetListenerHealthStatusResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetListenerHealthStatusResponseBody) GoString() string {
	return s.String()
}

func (s *GetListenerHealthStatusResponseBody) GetListenerHealthStatus() []*GetListenerHealthStatusResponseBodyListenerHealthStatus {
	return s.ListenerHealthStatus
}

func (s *GetListenerHealthStatusResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *GetListenerHealthStatusResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetListenerHealthStatusResponseBody) GetRuleHealthStatus() []*GetListenerHealthStatusResponseBodyRuleHealthStatus {
	return s.RuleHealthStatus
}

func (s *GetListenerHealthStatusResponseBody) SetListenerHealthStatus(v []*GetListenerHealthStatusResponseBodyListenerHealthStatus) *GetListenerHealthStatusResponseBody {
	s.ListenerHealthStatus = v
	return s
}

func (s *GetListenerHealthStatusResponseBody) SetNextToken(v string) *GetListenerHealthStatusResponseBody {
	s.NextToken = &v
	return s
}

func (s *GetListenerHealthStatusResponseBody) SetRequestId(v string) *GetListenerHealthStatusResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetListenerHealthStatusResponseBody) SetRuleHealthStatus(v []*GetListenerHealthStatusResponseBodyRuleHealthStatus) *GetListenerHealthStatusResponseBody {
	s.RuleHealthStatus = v
	return s
}

func (s *GetListenerHealthStatusResponseBody) Validate() error {
	if s.ListenerHealthStatus != nil {
		for _, item := range s.ListenerHealthStatus {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.RuleHealthStatus != nil {
		for _, item := range s.RuleHealthStatus {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetListenerHealthStatusResponseBodyListenerHealthStatus struct {
	// The listener ID of the instance.
	//
	// example:
	//
	// lsn-o4u54y73wq7b******
	ListenerId *string `json:"ListenerId,omitempty" xml:"ListenerId,omitempty"`
	// The listener port.
	//
	// example:
	//
	// 80
	ListenerPort *int32 `json:"ListenerPort,omitempty" xml:"ListenerPort,omitempty"`
	// The listener protocol.
	//
	// example:
	//
	// http
	ListenerProtocol *string `json:"ListenerProtocol,omitempty" xml:"ListenerProtocol,omitempty"`
	// The server group information.
	ServerGroupInfos []*GetListenerHealthStatusResponseBodyListenerHealthStatusServerGroupInfos `json:"ServerGroupInfos,omitempty" xml:"ServerGroupInfos,omitempty" type:"Repeated"`
}

func (s GetListenerHealthStatusResponseBodyListenerHealthStatus) String() string {
	return dara.Prettify(s)
}

func (s GetListenerHealthStatusResponseBodyListenerHealthStatus) GoString() string {
	return s.String()
}

func (s *GetListenerHealthStatusResponseBodyListenerHealthStatus) GetListenerId() *string {
	return s.ListenerId
}

func (s *GetListenerHealthStatusResponseBodyListenerHealthStatus) GetListenerPort() *int32 {
	return s.ListenerPort
}

func (s *GetListenerHealthStatusResponseBodyListenerHealthStatus) GetListenerProtocol() *string {
	return s.ListenerProtocol
}

func (s *GetListenerHealthStatusResponseBodyListenerHealthStatus) GetServerGroupInfos() []*GetListenerHealthStatusResponseBodyListenerHealthStatusServerGroupInfos {
	return s.ServerGroupInfos
}

func (s *GetListenerHealthStatusResponseBodyListenerHealthStatus) SetListenerId(v string) *GetListenerHealthStatusResponseBodyListenerHealthStatus {
	s.ListenerId = &v
	return s
}

func (s *GetListenerHealthStatusResponseBodyListenerHealthStatus) SetListenerPort(v int32) *GetListenerHealthStatusResponseBodyListenerHealthStatus {
	s.ListenerPort = &v
	return s
}

func (s *GetListenerHealthStatusResponseBodyListenerHealthStatus) SetListenerProtocol(v string) *GetListenerHealthStatusResponseBodyListenerHealthStatus {
	s.ListenerProtocol = &v
	return s
}

func (s *GetListenerHealthStatusResponseBodyListenerHealthStatus) SetServerGroupInfos(v []*GetListenerHealthStatusResponseBodyListenerHealthStatusServerGroupInfos) *GetListenerHealthStatusResponseBodyListenerHealthStatus {
	s.ServerGroupInfos = v
	return s
}

func (s *GetListenerHealthStatusResponseBodyListenerHealthStatus) Validate() error {
	if s.ServerGroupInfos != nil {
		for _, item := range s.ServerGroupInfos {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetListenerHealthStatusResponseBodyListenerHealthStatusServerGroupInfos struct {
	// The server group usage type. Valid values:
	//
	// - **ForwardGroup**: Forward to the server group.
	//
	// - **TrafficMirror**: Mirror traffic to the server group.
	//
	// example:
	//
	// TrafficMirror
	ActionType *string `json:"ActionType,omitempty" xml:"ActionType,omitempty"`
	// The health check status. Valid values: **on**: Health check is enabled.
	//
	// example:
	//
	// on
	HealthCheckEnabled *string `json:"HealthCheckEnabled,omitempty" xml:"HealthCheckEnabled,omitempty"`
	// The list of backend servers in abnormal state.
	NonNormalServers []*GetListenerHealthStatusResponseBodyListenerHealthStatusServerGroupInfosNonNormalServers `json:"NonNormalServers,omitempty" xml:"NonNormalServers,omitempty" type:"Repeated"`
	// The number of servers in the server group.
	//
	// example:
	//
	// 1
	ServerCount *int32 `json:"ServerCount,omitempty" xml:"ServerCount,omitempty"`
	// The associated server group ID.
	//
	// example:
	//
	// sgp-8ilqs4axp6******
	ServerGroupId *string `json:"ServerGroupId,omitempty" xml:"ServerGroupId,omitempty"`
}

func (s GetListenerHealthStatusResponseBodyListenerHealthStatusServerGroupInfos) String() string {
	return dara.Prettify(s)
}

func (s GetListenerHealthStatusResponseBodyListenerHealthStatusServerGroupInfos) GoString() string {
	return s.String()
}

func (s *GetListenerHealthStatusResponseBodyListenerHealthStatusServerGroupInfos) GetActionType() *string {
	return s.ActionType
}

func (s *GetListenerHealthStatusResponseBodyListenerHealthStatusServerGroupInfos) GetHealthCheckEnabled() *string {
	return s.HealthCheckEnabled
}

func (s *GetListenerHealthStatusResponseBodyListenerHealthStatusServerGroupInfos) GetNonNormalServers() []*GetListenerHealthStatusResponseBodyListenerHealthStatusServerGroupInfosNonNormalServers {
	return s.NonNormalServers
}

func (s *GetListenerHealthStatusResponseBodyListenerHealthStatusServerGroupInfos) GetServerCount() *int32 {
	return s.ServerCount
}

func (s *GetListenerHealthStatusResponseBodyListenerHealthStatusServerGroupInfos) GetServerGroupId() *string {
	return s.ServerGroupId
}

func (s *GetListenerHealthStatusResponseBodyListenerHealthStatusServerGroupInfos) SetActionType(v string) *GetListenerHealthStatusResponseBodyListenerHealthStatusServerGroupInfos {
	s.ActionType = &v
	return s
}

func (s *GetListenerHealthStatusResponseBodyListenerHealthStatusServerGroupInfos) SetHealthCheckEnabled(v string) *GetListenerHealthStatusResponseBodyListenerHealthStatusServerGroupInfos {
	s.HealthCheckEnabled = &v
	return s
}

func (s *GetListenerHealthStatusResponseBodyListenerHealthStatusServerGroupInfos) SetNonNormalServers(v []*GetListenerHealthStatusResponseBodyListenerHealthStatusServerGroupInfosNonNormalServers) *GetListenerHealthStatusResponseBodyListenerHealthStatusServerGroupInfos {
	s.NonNormalServers = v
	return s
}

func (s *GetListenerHealthStatusResponseBodyListenerHealthStatusServerGroupInfos) SetServerCount(v int32) *GetListenerHealthStatusResponseBodyListenerHealthStatusServerGroupInfos {
	s.ServerCount = &v
	return s
}

func (s *GetListenerHealthStatusResponseBodyListenerHealthStatusServerGroupInfos) SetServerGroupId(v string) *GetListenerHealthStatusResponseBodyListenerHealthStatusServerGroupInfos {
	s.ServerGroupId = &v
	return s
}

func (s *GetListenerHealthStatusResponseBodyListenerHealthStatusServerGroupInfos) Validate() error {
	if s.NonNormalServers != nil {
		for _, item := range s.NonNormalServers {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetListenerHealthStatusResponseBodyListenerHealthStatusServerGroupInfosNonNormalServers struct {
	// The backend server port.
	//
	// example:
	//
	// 90
	Port *int32 `json:"Port,omitempty" xml:"Port,omitempty"`
	// The reason for the abnormal state.
	Reason *GetListenerHealthStatusResponseBodyListenerHealthStatusServerGroupInfosNonNormalServersReason `json:"Reason,omitempty" xml:"Reason,omitempty" type:"Struct"`
	// The backend server ID.
	//
	// example:
	//
	// i-uf62h8v******
	ServerId *string `json:"ServerId,omitempty" xml:"ServerId,omitempty"`
	// The backend server IP address.
	//
	// example:
	//
	// 192.168.8.10
	ServerIp *string `json:"ServerIp,omitempty" xml:"ServerIp,omitempty"`
	// The health check status. Valid values:
	//
	// - **Initial**: Initializing. The SLB instance has health check configured, but no data is available.
	//
	// - **Unhealthy**: Unhealthy. The backend server has continuously reported an unhealthy state.
	//
	// - **Unused**: Not in use. The weight of the backend server is 0, or cross-zone load balancing is disabled and the backend server is not in the same zone as the Application Load Balancer (ALB) instance.
	//
	// - **Unavailable**: Not enabled. Health check is not enabled.
	//
	// example:
	//
	// Initial
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s GetListenerHealthStatusResponseBodyListenerHealthStatusServerGroupInfosNonNormalServers) String() string {
	return dara.Prettify(s)
}

func (s GetListenerHealthStatusResponseBodyListenerHealthStatusServerGroupInfosNonNormalServers) GoString() string {
	return s.String()
}

func (s *GetListenerHealthStatusResponseBodyListenerHealthStatusServerGroupInfosNonNormalServers) GetPort() *int32 {
	return s.Port
}

func (s *GetListenerHealthStatusResponseBodyListenerHealthStatusServerGroupInfosNonNormalServers) GetReason() *GetListenerHealthStatusResponseBodyListenerHealthStatusServerGroupInfosNonNormalServersReason {
	return s.Reason
}

func (s *GetListenerHealthStatusResponseBodyListenerHealthStatusServerGroupInfosNonNormalServers) GetServerId() *string {
	return s.ServerId
}

func (s *GetListenerHealthStatusResponseBodyListenerHealthStatusServerGroupInfosNonNormalServers) GetServerIp() *string {
	return s.ServerIp
}

func (s *GetListenerHealthStatusResponseBodyListenerHealthStatusServerGroupInfosNonNormalServers) GetStatus() *string {
	return s.Status
}

func (s *GetListenerHealthStatusResponseBodyListenerHealthStatusServerGroupInfosNonNormalServers) SetPort(v int32) *GetListenerHealthStatusResponseBodyListenerHealthStatusServerGroupInfosNonNormalServers {
	s.Port = &v
	return s
}

func (s *GetListenerHealthStatusResponseBodyListenerHealthStatusServerGroupInfosNonNormalServers) SetReason(v *GetListenerHealthStatusResponseBodyListenerHealthStatusServerGroupInfosNonNormalServersReason) *GetListenerHealthStatusResponseBodyListenerHealthStatusServerGroupInfosNonNormalServers {
	s.Reason = v
	return s
}

func (s *GetListenerHealthStatusResponseBodyListenerHealthStatusServerGroupInfosNonNormalServers) SetServerId(v string) *GetListenerHealthStatusResponseBodyListenerHealthStatusServerGroupInfosNonNormalServers {
	s.ServerId = &v
	return s
}

func (s *GetListenerHealthStatusResponseBodyListenerHealthStatusServerGroupInfosNonNormalServers) SetServerIp(v string) *GetListenerHealthStatusResponseBodyListenerHealthStatusServerGroupInfosNonNormalServers {
	s.ServerIp = &v
	return s
}

func (s *GetListenerHealthStatusResponseBodyListenerHealthStatusServerGroupInfosNonNormalServers) SetStatus(v string) *GetListenerHealthStatusResponseBodyListenerHealthStatusServerGroupInfosNonNormalServers {
	s.Status = &v
	return s
}

func (s *GetListenerHealthStatusResponseBodyListenerHealthStatusServerGroupInfosNonNormalServers) Validate() error {
	if s.Reason != nil {
		if err := s.Reason.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetListenerHealthStatusResponseBodyListenerHealthStatusServerGroupInfosNonNormalServersReason struct {
	// The actual response code returned by the backend server, such as **302**.
	//
	// > This value is returned only when **ReasonCode*	- is **RESPONSE_MISMATCH**.
	//
	// example:
	//
	// 302
	ActualResponse *string `json:"ActualResponse,omitempty" xml:"ActualResponse,omitempty"`
	// The expected response code from the backend server.
	//
	// Valid values: **HTTP_2xx**, **HTTP_3xx**, **HTTP_4xx**, and **HTTP_5xx**. Multiple response codes are separated by commas (,).
	//
	// > This value is returned only when **ReasonCode*	- is **RESPONSE_MISMATCH**.
	//
	// example:
	//
	// HTTP_2xx
	ExpectedResponse *string `json:"ExpectedResponse,omitempty" xml:"ExpectedResponse,omitempty"`
	// The detailed reason when **Status*	- is abnormal.
	//
	// Currently, only HTTP and HTTPS listeners and forwarding rules support viewing abnormal status reasons:
	//
	// - **CONNECT_TIMEOUT**: The Server Load Balancer (SLB) health check timed out when establishing a connection to the backend server.
	//
	// - **CONNECT_FAILED**: The SLB health check failed to establish a connection to the backend server.
	//
	// - **RECV_RESPONSE_FAILED**: The SLB health check failed to receive a response from the backend server.
	//
	// - **RECV_RESPONSE_TIMEOUT**: The SLB health check timed out when receiving a response from the backend server.
	//
	// - **SEND_REQUEST_FAILED**: The SLB health check failed to send a request to the backend server.
	//
	// - **SEND_REQUEST_TIMEOUT**: The SLB health check timed out when sending a request to the backend server.
	//
	// - **RESPONSE_FORMAT_ERROR**: The SLB health check received a response in an incorrect format from the backend server.
	//
	// - **RESPONSE_MISMATCH**: The response code received from the backend server during the SLB health check did not match the expected response code.
	//
	// example:
	//
	// RESPONSE_MISMATCH
	ReasonCode *string `json:"ReasonCode,omitempty" xml:"ReasonCode,omitempty"`
}

func (s GetListenerHealthStatusResponseBodyListenerHealthStatusServerGroupInfosNonNormalServersReason) String() string {
	return dara.Prettify(s)
}

func (s GetListenerHealthStatusResponseBodyListenerHealthStatusServerGroupInfosNonNormalServersReason) GoString() string {
	return s.String()
}

func (s *GetListenerHealthStatusResponseBodyListenerHealthStatusServerGroupInfosNonNormalServersReason) GetActualResponse() *string {
	return s.ActualResponse
}

func (s *GetListenerHealthStatusResponseBodyListenerHealthStatusServerGroupInfosNonNormalServersReason) GetExpectedResponse() *string {
	return s.ExpectedResponse
}

func (s *GetListenerHealthStatusResponseBodyListenerHealthStatusServerGroupInfosNonNormalServersReason) GetReasonCode() *string {
	return s.ReasonCode
}

func (s *GetListenerHealthStatusResponseBodyListenerHealthStatusServerGroupInfosNonNormalServersReason) SetActualResponse(v string) *GetListenerHealthStatusResponseBodyListenerHealthStatusServerGroupInfosNonNormalServersReason {
	s.ActualResponse = &v
	return s
}

func (s *GetListenerHealthStatusResponseBodyListenerHealthStatusServerGroupInfosNonNormalServersReason) SetExpectedResponse(v string) *GetListenerHealthStatusResponseBodyListenerHealthStatusServerGroupInfosNonNormalServersReason {
	s.ExpectedResponse = &v
	return s
}

func (s *GetListenerHealthStatusResponseBodyListenerHealthStatusServerGroupInfosNonNormalServersReason) SetReasonCode(v string) *GetListenerHealthStatusResponseBodyListenerHealthStatusServerGroupInfosNonNormalServersReason {
	s.ReasonCode = &v
	return s
}

func (s *GetListenerHealthStatusResponseBodyListenerHealthStatusServerGroupInfosNonNormalServersReason) Validate() error {
	return dara.Validate(s)
}

type GetListenerHealthStatusResponseBodyRuleHealthStatus struct {
	// The forwarding rule ID.
	//
	// example:
	//
	// rule-hp34s2h0xx1ht4nwo****
	RuleId *string `json:"RuleId,omitempty" xml:"RuleId,omitempty"`
	// The list of server groups.
	ServerGroupInfos []*GetListenerHealthStatusResponseBodyRuleHealthStatusServerGroupInfos `json:"ServerGroupInfos,omitempty" xml:"ServerGroupInfos,omitempty" type:"Repeated"`
}

func (s GetListenerHealthStatusResponseBodyRuleHealthStatus) String() string {
	return dara.Prettify(s)
}

func (s GetListenerHealthStatusResponseBodyRuleHealthStatus) GoString() string {
	return s.String()
}

func (s *GetListenerHealthStatusResponseBodyRuleHealthStatus) GetRuleId() *string {
	return s.RuleId
}

func (s *GetListenerHealthStatusResponseBodyRuleHealthStatus) GetServerGroupInfos() []*GetListenerHealthStatusResponseBodyRuleHealthStatusServerGroupInfos {
	return s.ServerGroupInfos
}

func (s *GetListenerHealthStatusResponseBodyRuleHealthStatus) SetRuleId(v string) *GetListenerHealthStatusResponseBodyRuleHealthStatus {
	s.RuleId = &v
	return s
}

func (s *GetListenerHealthStatusResponseBodyRuleHealthStatus) SetServerGroupInfos(v []*GetListenerHealthStatusResponseBodyRuleHealthStatusServerGroupInfos) *GetListenerHealthStatusResponseBodyRuleHealthStatus {
	s.ServerGroupInfos = v
	return s
}

func (s *GetListenerHealthStatusResponseBodyRuleHealthStatus) Validate() error {
	if s.ServerGroupInfos != nil {
		for _, item := range s.ServerGroupInfos {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetListenerHealthStatusResponseBodyRuleHealthStatusServerGroupInfos struct {
	// The server group usage type.
	//
	// example:
	//
	// TrafficMirror
	ActionType *string `json:"ActionType,omitempty" xml:"ActionType,omitempty"`
	// The health check status. Valid values: **on**: Health check is enabled.
	//
	// example:
	//
	// on
	HealthCheckEnabled *string `json:"HealthCheckEnabled,omitempty" xml:"HealthCheckEnabled,omitempty"`
	// The list of backend servers in abnormal state.
	NonNormalServers []*GetListenerHealthStatusResponseBodyRuleHealthStatusServerGroupInfosNonNormalServers `json:"NonNormalServers,omitempty" xml:"NonNormalServers,omitempty" type:"Repeated"`
	// The number of servers in the server group.
	//
	// example:
	//
	// 1
	ServerCount *int64 `json:"ServerCount,omitempty" xml:"ServerCount,omitempty"`
	// The associated server group ID.
	//
	// example:
	//
	// sgp-8ilqs4axp6******
	ServerGroupId *string `json:"ServerGroupId,omitempty" xml:"ServerGroupId,omitempty"`
}

func (s GetListenerHealthStatusResponseBodyRuleHealthStatusServerGroupInfos) String() string {
	return dara.Prettify(s)
}

func (s GetListenerHealthStatusResponseBodyRuleHealthStatusServerGroupInfos) GoString() string {
	return s.String()
}

func (s *GetListenerHealthStatusResponseBodyRuleHealthStatusServerGroupInfos) GetActionType() *string {
	return s.ActionType
}

func (s *GetListenerHealthStatusResponseBodyRuleHealthStatusServerGroupInfos) GetHealthCheckEnabled() *string {
	return s.HealthCheckEnabled
}

func (s *GetListenerHealthStatusResponseBodyRuleHealthStatusServerGroupInfos) GetNonNormalServers() []*GetListenerHealthStatusResponseBodyRuleHealthStatusServerGroupInfosNonNormalServers {
	return s.NonNormalServers
}

func (s *GetListenerHealthStatusResponseBodyRuleHealthStatusServerGroupInfos) GetServerCount() *int64 {
	return s.ServerCount
}

func (s *GetListenerHealthStatusResponseBodyRuleHealthStatusServerGroupInfos) GetServerGroupId() *string {
	return s.ServerGroupId
}

func (s *GetListenerHealthStatusResponseBodyRuleHealthStatusServerGroupInfos) SetActionType(v string) *GetListenerHealthStatusResponseBodyRuleHealthStatusServerGroupInfos {
	s.ActionType = &v
	return s
}

func (s *GetListenerHealthStatusResponseBodyRuleHealthStatusServerGroupInfos) SetHealthCheckEnabled(v string) *GetListenerHealthStatusResponseBodyRuleHealthStatusServerGroupInfos {
	s.HealthCheckEnabled = &v
	return s
}

func (s *GetListenerHealthStatusResponseBodyRuleHealthStatusServerGroupInfos) SetNonNormalServers(v []*GetListenerHealthStatusResponseBodyRuleHealthStatusServerGroupInfosNonNormalServers) *GetListenerHealthStatusResponseBodyRuleHealthStatusServerGroupInfos {
	s.NonNormalServers = v
	return s
}

func (s *GetListenerHealthStatusResponseBodyRuleHealthStatusServerGroupInfos) SetServerCount(v int64) *GetListenerHealthStatusResponseBodyRuleHealthStatusServerGroupInfos {
	s.ServerCount = &v
	return s
}

func (s *GetListenerHealthStatusResponseBodyRuleHealthStatusServerGroupInfos) SetServerGroupId(v string) *GetListenerHealthStatusResponseBodyRuleHealthStatusServerGroupInfos {
	s.ServerGroupId = &v
	return s
}

func (s *GetListenerHealthStatusResponseBodyRuleHealthStatusServerGroupInfos) Validate() error {
	if s.NonNormalServers != nil {
		for _, item := range s.NonNormalServers {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetListenerHealthStatusResponseBodyRuleHealthStatusServerGroupInfosNonNormalServers struct {
	// The backend server port.
	//
	// example:
	//
	// 90
	Port *int32 `json:"Port,omitempty" xml:"Port,omitempty"`
	// The reason for the abnormal state.
	Reason *GetListenerHealthStatusResponseBodyRuleHealthStatusServerGroupInfosNonNormalServersReason `json:"Reason,omitempty" xml:"Reason,omitempty" type:"Struct"`
	// The backend server ID.
	//
	// example:
	//
	// i-uf62h8v******
	ServerId *string `json:"ServerId,omitempty" xml:"ServerId,omitempty"`
	// The backend server group IP address.
	//
	// example:
	//
	// 192.168.2.11
	ServerIp *string `json:"ServerIp,omitempty" xml:"ServerIp,omitempty"`
	// The health check status. Valid values:
	//
	// - **Initial**: Initializing. The SLB instance has health check configured, but no data is available.
	//
	// - **Unhealthy**: Unhealthy. The backend server has continuously reported an unhealthy state.
	//
	// - **Unused**: Not in use. The weight of the backend server is 0, or cross-zone load balancing is disabled and the backend server is not in the same zone as the ALB instance.
	//
	// - **Unavailable**: Not enabled. Health check is not enabled.
	//
	// example:
	//
	// Initial
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s GetListenerHealthStatusResponseBodyRuleHealthStatusServerGroupInfosNonNormalServers) String() string {
	return dara.Prettify(s)
}

func (s GetListenerHealthStatusResponseBodyRuleHealthStatusServerGroupInfosNonNormalServers) GoString() string {
	return s.String()
}

func (s *GetListenerHealthStatusResponseBodyRuleHealthStatusServerGroupInfosNonNormalServers) GetPort() *int32 {
	return s.Port
}

func (s *GetListenerHealthStatusResponseBodyRuleHealthStatusServerGroupInfosNonNormalServers) GetReason() *GetListenerHealthStatusResponseBodyRuleHealthStatusServerGroupInfosNonNormalServersReason {
	return s.Reason
}

func (s *GetListenerHealthStatusResponseBodyRuleHealthStatusServerGroupInfosNonNormalServers) GetServerId() *string {
	return s.ServerId
}

func (s *GetListenerHealthStatusResponseBodyRuleHealthStatusServerGroupInfosNonNormalServers) GetServerIp() *string {
	return s.ServerIp
}

func (s *GetListenerHealthStatusResponseBodyRuleHealthStatusServerGroupInfosNonNormalServers) GetStatus() *string {
	return s.Status
}

func (s *GetListenerHealthStatusResponseBodyRuleHealthStatusServerGroupInfosNonNormalServers) SetPort(v int32) *GetListenerHealthStatusResponseBodyRuleHealthStatusServerGroupInfosNonNormalServers {
	s.Port = &v
	return s
}

func (s *GetListenerHealthStatusResponseBodyRuleHealthStatusServerGroupInfosNonNormalServers) SetReason(v *GetListenerHealthStatusResponseBodyRuleHealthStatusServerGroupInfosNonNormalServersReason) *GetListenerHealthStatusResponseBodyRuleHealthStatusServerGroupInfosNonNormalServers {
	s.Reason = v
	return s
}

func (s *GetListenerHealthStatusResponseBodyRuleHealthStatusServerGroupInfosNonNormalServers) SetServerId(v string) *GetListenerHealthStatusResponseBodyRuleHealthStatusServerGroupInfosNonNormalServers {
	s.ServerId = &v
	return s
}

func (s *GetListenerHealthStatusResponseBodyRuleHealthStatusServerGroupInfosNonNormalServers) SetServerIp(v string) *GetListenerHealthStatusResponseBodyRuleHealthStatusServerGroupInfosNonNormalServers {
	s.ServerIp = &v
	return s
}

func (s *GetListenerHealthStatusResponseBodyRuleHealthStatusServerGroupInfosNonNormalServers) SetStatus(v string) *GetListenerHealthStatusResponseBodyRuleHealthStatusServerGroupInfosNonNormalServers {
	s.Status = &v
	return s
}

func (s *GetListenerHealthStatusResponseBodyRuleHealthStatusServerGroupInfosNonNormalServers) Validate() error {
	if s.Reason != nil {
		if err := s.Reason.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetListenerHealthStatusResponseBodyRuleHealthStatusServerGroupInfosNonNormalServersReason struct {
	// The actual response code returned by the backend server, such as **302**.
	//
	// > This value is returned only when **ReasonCode*	- is **RESPONSE_MISMATCH**.
	//
	// example:
	//
	// 302
	ActualResponse *string `json:"ActualResponse,omitempty" xml:"ActualResponse,omitempty"`
	// The expected response code from the backend server.
	//
	// Valid values: **HTTP_2xx**, **HTTP_3xx**, **HTTP_4xx**, and **HTTP_5xx**. Multiple response codes are separated by commas (,).
	//
	// > This value is returned only when **ReasonCode*	- is **RESPONSE_MISMATCH**.
	//
	// example:
	//
	// HTTP_2xx
	ExpectedResponse *string `json:"ExpectedResponse,omitempty" xml:"ExpectedResponse,omitempty"`
	// The detailed reason when **Status*	- is abnormal.
	//
	// Currently, only HTTP and HTTPS listeners and forwarding rules support viewing abnormal status reasons:
	//
	// - **CONNECT_TIMEOUT**: The Server Load Balancer (SLB) health check timed out when establishing a connection to the backend server.
	//
	// - **CONNECT_FAILED**: The SLB health check failed to establish a connection to the backend server.
	//
	// - **RECV_RESPONSE_FAILED**: The SLB health check failed to receive a response from the backend server.
	//
	// - **RECV_RESPONSE_TIMEOUT**: The SLB health check timed out when receiving a response from the backend server.
	//
	// - **SEND_REQUEST_FAILED**: The SLB health check failed to send a request to the backend server.
	//
	// - **SEND_REQUEST_TIMEOUT**: The SLB health check timed out when sending a request to the backend server.
	//
	// - **RESPONSE_FORMAT_ERROR**: The SLB health check received a response in an incorrect format from the backend server.
	//
	// - **RESPONSE_MISMATCH**: The response code received from the backend server during the SLB health check did not match the expected response code.
	//
	// example:
	//
	// RESPONSE_MISMATCH
	ReasonCode *string `json:"ReasonCode,omitempty" xml:"ReasonCode,omitempty"`
}

func (s GetListenerHealthStatusResponseBodyRuleHealthStatusServerGroupInfosNonNormalServersReason) String() string {
	return dara.Prettify(s)
}

func (s GetListenerHealthStatusResponseBodyRuleHealthStatusServerGroupInfosNonNormalServersReason) GoString() string {
	return s.String()
}

func (s *GetListenerHealthStatusResponseBodyRuleHealthStatusServerGroupInfosNonNormalServersReason) GetActualResponse() *string {
	return s.ActualResponse
}

func (s *GetListenerHealthStatusResponseBodyRuleHealthStatusServerGroupInfosNonNormalServersReason) GetExpectedResponse() *string {
	return s.ExpectedResponse
}

func (s *GetListenerHealthStatusResponseBodyRuleHealthStatusServerGroupInfosNonNormalServersReason) GetReasonCode() *string {
	return s.ReasonCode
}

func (s *GetListenerHealthStatusResponseBodyRuleHealthStatusServerGroupInfosNonNormalServersReason) SetActualResponse(v string) *GetListenerHealthStatusResponseBodyRuleHealthStatusServerGroupInfosNonNormalServersReason {
	s.ActualResponse = &v
	return s
}

func (s *GetListenerHealthStatusResponseBodyRuleHealthStatusServerGroupInfosNonNormalServersReason) SetExpectedResponse(v string) *GetListenerHealthStatusResponseBodyRuleHealthStatusServerGroupInfosNonNormalServersReason {
	s.ExpectedResponse = &v
	return s
}

func (s *GetListenerHealthStatusResponseBodyRuleHealthStatusServerGroupInfosNonNormalServersReason) SetReasonCode(v string) *GetListenerHealthStatusResponseBodyRuleHealthStatusServerGroupInfosNonNormalServersReason {
	s.ReasonCode = &v
	return s
}

func (s *GetListenerHealthStatusResponseBodyRuleHealthStatusServerGroupInfosNonNormalServersReason) Validate() error {
	return dara.Validate(s)
}
