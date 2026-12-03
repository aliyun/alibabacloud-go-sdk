// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSummaryResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DescribeSummaryResponseBody
	GetCode() *string
	SetDbServerCount(v int64) *DescribeSummaryResponseBody
	GetDbServerCount() *int64
	SetMessage(v string) *DescribeSummaryResponseBody
	GetMessage() *string
	SetReplicationDetails(v *DescribeSummaryResponseBodyReplicationDetails) *DescribeSummaryResponseBody
	GetReplicationDetails() *DescribeSummaryResponseBodyReplicationDetails
	SetRequestId(v string) *DescribeSummaryResponseBody
	GetRequestId() *string
	SetServerCount(v int64) *DescribeSummaryResponseBody
	GetServerCount() *int64
	SetSiteCount(v int64) *DescribeSummaryResponseBody
	GetSiteCount() *int64
	SetSuccess(v bool) *DescribeSummaryResponseBody
	GetSuccess() *bool
	SetTotalSize(v int64) *DescribeSummaryResponseBody
	GetTotalSize() *int64
}

type DescribeSummaryResponseBody struct {
	// The status code.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The number of database servers.
	//
	// example:
	//
	// 0
	DbServerCount *int64 `json:"DbServerCount,omitempty" xml:"DbServerCount,omitempty"`
	// The returned message.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The replication status statistics information.
	ReplicationDetails *DescribeSummaryResponseBodyReplicationDetails `json:"ReplicationDetails,omitempty" xml:"ReplicationDetails,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// DE78056B-E82A-52FD-BF5E-F737D8B63845
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The total number of protected servers.
	//
	// example:
	//
	// 2
	ServerCount *int64 `json:"ServerCount,omitempty" xml:"ServerCount,omitempty"`
	// The number of sites.
	//
	// example:
	//
	// 4
	SiteCount *int64 `json:"SiteCount,omitempty" xml:"SiteCount,omitempty"`
	// Indicates whether the request is successful.
	//
	// example:
	//
	// True
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The total number of site pairs.
	//
	// example:
	//
	// 10
	TotalSize *int64 `json:"TotalSize,omitempty" xml:"TotalSize,omitempty"`
}

func (s DescribeSummaryResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeSummaryResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeSummaryResponseBody) GetCode() *string {
	return s.Code
}

func (s *DescribeSummaryResponseBody) GetDbServerCount() *int64 {
	return s.DbServerCount
}

func (s *DescribeSummaryResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DescribeSummaryResponseBody) GetReplicationDetails() *DescribeSummaryResponseBodyReplicationDetails {
	return s.ReplicationDetails
}

func (s *DescribeSummaryResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeSummaryResponseBody) GetServerCount() *int64 {
	return s.ServerCount
}

func (s *DescribeSummaryResponseBody) GetSiteCount() *int64 {
	return s.SiteCount
}

func (s *DescribeSummaryResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DescribeSummaryResponseBody) GetTotalSize() *int64 {
	return s.TotalSize
}

func (s *DescribeSummaryResponseBody) SetCode(v string) *DescribeSummaryResponseBody {
	s.Code = &v
	return s
}

func (s *DescribeSummaryResponseBody) SetDbServerCount(v int64) *DescribeSummaryResponseBody {
	s.DbServerCount = &v
	return s
}

func (s *DescribeSummaryResponseBody) SetMessage(v string) *DescribeSummaryResponseBody {
	s.Message = &v
	return s
}

func (s *DescribeSummaryResponseBody) SetReplicationDetails(v *DescribeSummaryResponseBodyReplicationDetails) *DescribeSummaryResponseBody {
	s.ReplicationDetails = v
	return s
}

func (s *DescribeSummaryResponseBody) SetRequestId(v string) *DescribeSummaryResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeSummaryResponseBody) SetServerCount(v int64) *DescribeSummaryResponseBody {
	s.ServerCount = &v
	return s
}

func (s *DescribeSummaryResponseBody) SetSiteCount(v int64) *DescribeSummaryResponseBody {
	s.SiteCount = &v
	return s
}

func (s *DescribeSummaryResponseBody) SetSuccess(v bool) *DescribeSummaryResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeSummaryResponseBody) SetTotalSize(v int64) *DescribeSummaryResponseBody {
	s.TotalSize = &v
	return s
}

func (s *DescribeSummaryResponseBody) Validate() error {
	if s.ReplicationDetails != nil {
		if err := s.ReplicationDetails.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeSummaryResponseBodyReplicationDetails struct {
	CriticalServers      *DescribeSummaryResponseBodyReplicationDetailsCriticalServers      `json:"CriticalServers,omitempty" xml:"CriticalServers,omitempty" type:"Struct"`
	NotApplicableServers *DescribeSummaryResponseBodyReplicationDetailsNotApplicableServers `json:"NotApplicableServers,omitempty" xml:"NotApplicableServers,omitempty" type:"Struct"`
	WarningServers       *DescribeSummaryResponseBodyReplicationDetailsWarningServers       `json:"WarningServers,omitempty" xml:"WarningServers,omitempty" type:"Struct"`
}

func (s DescribeSummaryResponseBodyReplicationDetails) String() string {
	return dara.Prettify(s)
}

func (s DescribeSummaryResponseBodyReplicationDetails) GoString() string {
	return s.String()
}

func (s *DescribeSummaryResponseBodyReplicationDetails) GetCriticalServers() *DescribeSummaryResponseBodyReplicationDetailsCriticalServers {
	return s.CriticalServers
}

func (s *DescribeSummaryResponseBodyReplicationDetails) GetNotApplicableServers() *DescribeSummaryResponseBodyReplicationDetailsNotApplicableServers {
	return s.NotApplicableServers
}

func (s *DescribeSummaryResponseBodyReplicationDetails) GetWarningServers() *DescribeSummaryResponseBodyReplicationDetailsWarningServers {
	return s.WarningServers
}

func (s *DescribeSummaryResponseBodyReplicationDetails) SetCriticalServers(v *DescribeSummaryResponseBodyReplicationDetailsCriticalServers) *DescribeSummaryResponseBodyReplicationDetails {
	s.CriticalServers = v
	return s
}

func (s *DescribeSummaryResponseBodyReplicationDetails) SetNotApplicableServers(v *DescribeSummaryResponseBodyReplicationDetailsNotApplicableServers) *DescribeSummaryResponseBodyReplicationDetails {
	s.NotApplicableServers = v
	return s
}

func (s *DescribeSummaryResponseBodyReplicationDetails) SetWarningServers(v *DescribeSummaryResponseBodyReplicationDetailsWarningServers) *DescribeSummaryResponseBodyReplicationDetails {
	s.WarningServers = v
	return s
}

func (s *DescribeSummaryResponseBodyReplicationDetails) Validate() error {
	if s.CriticalServers != nil {
		if err := s.CriticalServers.Validate(); err != nil {
			return err
		}
	}
	if s.NotApplicableServers != nil {
		if err := s.NotApplicableServers.Validate(); err != nil {
			return err
		}
	}
	if s.WarningServers != nil {
		if err := s.WarningServers.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeSummaryResponseBodyReplicationDetailsCriticalServers struct {
	CriticalServer []*DescribeSummaryResponseBodyReplicationDetailsCriticalServersCriticalServer `json:"criticalServer,omitempty" xml:"criticalServer,omitempty" type:"Repeated"`
}

func (s DescribeSummaryResponseBodyReplicationDetailsCriticalServers) String() string {
	return dara.Prettify(s)
}

func (s DescribeSummaryResponseBodyReplicationDetailsCriticalServers) GoString() string {
	return s.String()
}

func (s *DescribeSummaryResponseBodyReplicationDetailsCriticalServers) GetCriticalServer() []*DescribeSummaryResponseBodyReplicationDetailsCriticalServersCriticalServer {
	return s.CriticalServer
}

func (s *DescribeSummaryResponseBodyReplicationDetailsCriticalServers) SetCriticalServer(v []*DescribeSummaryResponseBodyReplicationDetailsCriticalServersCriticalServer) *DescribeSummaryResponseBodyReplicationDetailsCriticalServers {
	s.CriticalServer = v
	return s
}

func (s *DescribeSummaryResponseBodyReplicationDetailsCriticalServers) Validate() error {
	if s.CriticalServer != nil {
		for _, item := range s.CriticalServer {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeSummaryResponseBodyReplicationDetailsCriticalServersCriticalServer struct {
	ConnectionStatus *string `json:"ConnectionStatus,omitempty" xml:"ConnectionStatus,omitempty"`
	InstanceId       *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	Rpo              *int64  `json:"Rpo,omitempty" xml:"Rpo,omitempty"`
	ServerId         *string `json:"ServerId,omitempty" xml:"ServerId,omitempty"`
	SitePairId       *string `json:"SitePairId,omitempty" xml:"SitePairId,omitempty"`
	Status           *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s DescribeSummaryResponseBodyReplicationDetailsCriticalServersCriticalServer) String() string {
	return dara.Prettify(s)
}

func (s DescribeSummaryResponseBodyReplicationDetailsCriticalServersCriticalServer) GoString() string {
	return s.String()
}

func (s *DescribeSummaryResponseBodyReplicationDetailsCriticalServersCriticalServer) GetConnectionStatus() *string {
	return s.ConnectionStatus
}

func (s *DescribeSummaryResponseBodyReplicationDetailsCriticalServersCriticalServer) GetInstanceId() *string {
	return s.InstanceId
}

func (s *DescribeSummaryResponseBodyReplicationDetailsCriticalServersCriticalServer) GetRpo() *int64 {
	return s.Rpo
}

func (s *DescribeSummaryResponseBodyReplicationDetailsCriticalServersCriticalServer) GetServerId() *string {
	return s.ServerId
}

func (s *DescribeSummaryResponseBodyReplicationDetailsCriticalServersCriticalServer) GetSitePairId() *string {
	return s.SitePairId
}

func (s *DescribeSummaryResponseBodyReplicationDetailsCriticalServersCriticalServer) GetStatus() *string {
	return s.Status
}

func (s *DescribeSummaryResponseBodyReplicationDetailsCriticalServersCriticalServer) SetConnectionStatus(v string) *DescribeSummaryResponseBodyReplicationDetailsCriticalServersCriticalServer {
	s.ConnectionStatus = &v
	return s
}

func (s *DescribeSummaryResponseBodyReplicationDetailsCriticalServersCriticalServer) SetInstanceId(v string) *DescribeSummaryResponseBodyReplicationDetailsCriticalServersCriticalServer {
	s.InstanceId = &v
	return s
}

func (s *DescribeSummaryResponseBodyReplicationDetailsCriticalServersCriticalServer) SetRpo(v int64) *DescribeSummaryResponseBodyReplicationDetailsCriticalServersCriticalServer {
	s.Rpo = &v
	return s
}

func (s *DescribeSummaryResponseBodyReplicationDetailsCriticalServersCriticalServer) SetServerId(v string) *DescribeSummaryResponseBodyReplicationDetailsCriticalServersCriticalServer {
	s.ServerId = &v
	return s
}

func (s *DescribeSummaryResponseBodyReplicationDetailsCriticalServersCriticalServer) SetSitePairId(v string) *DescribeSummaryResponseBodyReplicationDetailsCriticalServersCriticalServer {
	s.SitePairId = &v
	return s
}

func (s *DescribeSummaryResponseBodyReplicationDetailsCriticalServersCriticalServer) SetStatus(v string) *DescribeSummaryResponseBodyReplicationDetailsCriticalServersCriticalServer {
	s.Status = &v
	return s
}

func (s *DescribeSummaryResponseBodyReplicationDetailsCriticalServersCriticalServer) Validate() error {
	return dara.Validate(s)
}

type DescribeSummaryResponseBodyReplicationDetailsNotApplicableServers struct {
	NotApplicableServer []*DescribeSummaryResponseBodyReplicationDetailsNotApplicableServersNotApplicableServer `json:"notApplicableServer,omitempty" xml:"notApplicableServer,omitempty" type:"Repeated"`
}

func (s DescribeSummaryResponseBodyReplicationDetailsNotApplicableServers) String() string {
	return dara.Prettify(s)
}

func (s DescribeSummaryResponseBodyReplicationDetailsNotApplicableServers) GoString() string {
	return s.String()
}

func (s *DescribeSummaryResponseBodyReplicationDetailsNotApplicableServers) GetNotApplicableServer() []*DescribeSummaryResponseBodyReplicationDetailsNotApplicableServersNotApplicableServer {
	return s.NotApplicableServer
}

func (s *DescribeSummaryResponseBodyReplicationDetailsNotApplicableServers) SetNotApplicableServer(v []*DescribeSummaryResponseBodyReplicationDetailsNotApplicableServersNotApplicableServer) *DescribeSummaryResponseBodyReplicationDetailsNotApplicableServers {
	s.NotApplicableServer = v
	return s
}

func (s *DescribeSummaryResponseBodyReplicationDetailsNotApplicableServers) Validate() error {
	if s.NotApplicableServer != nil {
		for _, item := range s.NotApplicableServer {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeSummaryResponseBodyReplicationDetailsNotApplicableServersNotApplicableServer struct {
	ConnectionStatus *string `json:"ConnectionStatus,omitempty" xml:"ConnectionStatus,omitempty"`
	InstanceId       *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	Rpo              *int64  `json:"Rpo,omitempty" xml:"Rpo,omitempty"`
	ServerId         *string `json:"ServerId,omitempty" xml:"ServerId,omitempty"`
	SitePairId       *string `json:"SitePairId,omitempty" xml:"SitePairId,omitempty"`
	Status           *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s DescribeSummaryResponseBodyReplicationDetailsNotApplicableServersNotApplicableServer) String() string {
	return dara.Prettify(s)
}

func (s DescribeSummaryResponseBodyReplicationDetailsNotApplicableServersNotApplicableServer) GoString() string {
	return s.String()
}

func (s *DescribeSummaryResponseBodyReplicationDetailsNotApplicableServersNotApplicableServer) GetConnectionStatus() *string {
	return s.ConnectionStatus
}

func (s *DescribeSummaryResponseBodyReplicationDetailsNotApplicableServersNotApplicableServer) GetInstanceId() *string {
	return s.InstanceId
}

func (s *DescribeSummaryResponseBodyReplicationDetailsNotApplicableServersNotApplicableServer) GetRpo() *int64 {
	return s.Rpo
}

func (s *DescribeSummaryResponseBodyReplicationDetailsNotApplicableServersNotApplicableServer) GetServerId() *string {
	return s.ServerId
}

func (s *DescribeSummaryResponseBodyReplicationDetailsNotApplicableServersNotApplicableServer) GetSitePairId() *string {
	return s.SitePairId
}

func (s *DescribeSummaryResponseBodyReplicationDetailsNotApplicableServersNotApplicableServer) GetStatus() *string {
	return s.Status
}

func (s *DescribeSummaryResponseBodyReplicationDetailsNotApplicableServersNotApplicableServer) SetConnectionStatus(v string) *DescribeSummaryResponseBodyReplicationDetailsNotApplicableServersNotApplicableServer {
	s.ConnectionStatus = &v
	return s
}

func (s *DescribeSummaryResponseBodyReplicationDetailsNotApplicableServersNotApplicableServer) SetInstanceId(v string) *DescribeSummaryResponseBodyReplicationDetailsNotApplicableServersNotApplicableServer {
	s.InstanceId = &v
	return s
}

func (s *DescribeSummaryResponseBodyReplicationDetailsNotApplicableServersNotApplicableServer) SetRpo(v int64) *DescribeSummaryResponseBodyReplicationDetailsNotApplicableServersNotApplicableServer {
	s.Rpo = &v
	return s
}

func (s *DescribeSummaryResponseBodyReplicationDetailsNotApplicableServersNotApplicableServer) SetServerId(v string) *DescribeSummaryResponseBodyReplicationDetailsNotApplicableServersNotApplicableServer {
	s.ServerId = &v
	return s
}

func (s *DescribeSummaryResponseBodyReplicationDetailsNotApplicableServersNotApplicableServer) SetSitePairId(v string) *DescribeSummaryResponseBodyReplicationDetailsNotApplicableServersNotApplicableServer {
	s.SitePairId = &v
	return s
}

func (s *DescribeSummaryResponseBodyReplicationDetailsNotApplicableServersNotApplicableServer) SetStatus(v string) *DescribeSummaryResponseBodyReplicationDetailsNotApplicableServersNotApplicableServer {
	s.Status = &v
	return s
}

func (s *DescribeSummaryResponseBodyReplicationDetailsNotApplicableServersNotApplicableServer) Validate() error {
	return dara.Validate(s)
}

type DescribeSummaryResponseBodyReplicationDetailsWarningServers struct {
	WarningServer []*DescribeSummaryResponseBodyReplicationDetailsWarningServersWarningServer `json:"warningServer,omitempty" xml:"warningServer,omitempty" type:"Repeated"`
}

func (s DescribeSummaryResponseBodyReplicationDetailsWarningServers) String() string {
	return dara.Prettify(s)
}

func (s DescribeSummaryResponseBodyReplicationDetailsWarningServers) GoString() string {
	return s.String()
}

func (s *DescribeSummaryResponseBodyReplicationDetailsWarningServers) GetWarningServer() []*DescribeSummaryResponseBodyReplicationDetailsWarningServersWarningServer {
	return s.WarningServer
}

func (s *DescribeSummaryResponseBodyReplicationDetailsWarningServers) SetWarningServer(v []*DescribeSummaryResponseBodyReplicationDetailsWarningServersWarningServer) *DescribeSummaryResponseBodyReplicationDetailsWarningServers {
	s.WarningServer = v
	return s
}

func (s *DescribeSummaryResponseBodyReplicationDetailsWarningServers) Validate() error {
	if s.WarningServer != nil {
		for _, item := range s.WarningServer {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeSummaryResponseBodyReplicationDetailsWarningServersWarningServer struct {
	ConnectionStatus *string `json:"ConnectionStatus,omitempty" xml:"ConnectionStatus,omitempty"`
	InstanceId       *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	Rpo              *int64  `json:"Rpo,omitempty" xml:"Rpo,omitempty"`
	ServerId         *string `json:"ServerId,omitempty" xml:"ServerId,omitempty"`
	SitePairId       *string `json:"SitePairId,omitempty" xml:"SitePairId,omitempty"`
	Status           *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s DescribeSummaryResponseBodyReplicationDetailsWarningServersWarningServer) String() string {
	return dara.Prettify(s)
}

func (s DescribeSummaryResponseBodyReplicationDetailsWarningServersWarningServer) GoString() string {
	return s.String()
}

func (s *DescribeSummaryResponseBodyReplicationDetailsWarningServersWarningServer) GetConnectionStatus() *string {
	return s.ConnectionStatus
}

func (s *DescribeSummaryResponseBodyReplicationDetailsWarningServersWarningServer) GetInstanceId() *string {
	return s.InstanceId
}

func (s *DescribeSummaryResponseBodyReplicationDetailsWarningServersWarningServer) GetRpo() *int64 {
	return s.Rpo
}

func (s *DescribeSummaryResponseBodyReplicationDetailsWarningServersWarningServer) GetServerId() *string {
	return s.ServerId
}

func (s *DescribeSummaryResponseBodyReplicationDetailsWarningServersWarningServer) GetSitePairId() *string {
	return s.SitePairId
}

func (s *DescribeSummaryResponseBodyReplicationDetailsWarningServersWarningServer) GetStatus() *string {
	return s.Status
}

func (s *DescribeSummaryResponseBodyReplicationDetailsWarningServersWarningServer) SetConnectionStatus(v string) *DescribeSummaryResponseBodyReplicationDetailsWarningServersWarningServer {
	s.ConnectionStatus = &v
	return s
}

func (s *DescribeSummaryResponseBodyReplicationDetailsWarningServersWarningServer) SetInstanceId(v string) *DescribeSummaryResponseBodyReplicationDetailsWarningServersWarningServer {
	s.InstanceId = &v
	return s
}

func (s *DescribeSummaryResponseBodyReplicationDetailsWarningServersWarningServer) SetRpo(v int64) *DescribeSummaryResponseBodyReplicationDetailsWarningServersWarningServer {
	s.Rpo = &v
	return s
}

func (s *DescribeSummaryResponseBodyReplicationDetailsWarningServersWarningServer) SetServerId(v string) *DescribeSummaryResponseBodyReplicationDetailsWarningServersWarningServer {
	s.ServerId = &v
	return s
}

func (s *DescribeSummaryResponseBodyReplicationDetailsWarningServersWarningServer) SetSitePairId(v string) *DescribeSummaryResponseBodyReplicationDetailsWarningServersWarningServer {
	s.SitePairId = &v
	return s
}

func (s *DescribeSummaryResponseBodyReplicationDetailsWarningServersWarningServer) SetStatus(v string) *DescribeSummaryResponseBodyReplicationDetailsWarningServersWarningServer {
	s.Status = &v
	return s
}

func (s *DescribeSummaryResponseBodyReplicationDetailsWarningServersWarningServer) Validate() error {
	return dara.Validate(s)
}
