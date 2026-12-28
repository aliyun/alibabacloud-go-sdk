// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iResetLogShipperRequest interface {
	dara.Model
	String() string
	GoString() string
	SetHotTtl(v int32) *ResetLogShipperRequest
	GetHotTtl() *int32
	SetLogMetaList(v []*ResetLogShipperRequestLogMetaList) *ResetLogShipperRequest
	GetLogMetaList() []*ResetLogShipperRequestLogMetaList
	SetResourceDirectoryAccountId(v int64) *ResetLogShipperRequest
	GetResourceDirectoryAccountId() *int64
	SetTtl(v int32) *ResetLogShipperRequest
	GetTtl() *int32
}

type ResetLogShipperRequest struct {
	// The global retention period of data in the hot storage tier.
	//
	// > The value must be greater than or equal to 7 days and less than the log retention period.
	//
	// example:
	//
	// 7
	HotTtl *int32 `json:"HotTtl,omitempty" xml:"HotTtl,omitempty"`
	// The configuration information of the log analysis feature in Security Center.
	LogMetaList []*ResetLogShipperRequestLogMetaList `json:"LogMetaList,omitempty" xml:"LogMetaList,omitempty" type:"Repeated"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain the value of this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The global log retention period in days.
	//
	// > This parameter is supported only in the pay-as-you-go billing mode for logs.
	//
	// example:
	//
	// 180
	Ttl *int32 `json:"Ttl,omitempty" xml:"Ttl,omitempty"`
}

func (s ResetLogShipperRequest) String() string {
	return dara.Prettify(s)
}

func (s ResetLogShipperRequest) GoString() string {
	return s.String()
}

func (s *ResetLogShipperRequest) GetHotTtl() *int32 {
	return s.HotTtl
}

func (s *ResetLogShipperRequest) GetLogMetaList() []*ResetLogShipperRequestLogMetaList {
	return s.LogMetaList
}

func (s *ResetLogShipperRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ResetLogShipperRequest) GetTtl() *int32 {
	return s.Ttl
}

func (s *ResetLogShipperRequest) SetHotTtl(v int32) *ResetLogShipperRequest {
	s.HotTtl = &v
	return s
}

func (s *ResetLogShipperRequest) SetLogMetaList(v []*ResetLogShipperRequestLogMetaList) *ResetLogShipperRequest {
	s.LogMetaList = v
	return s
}

func (s *ResetLogShipperRequest) SetResourceDirectoryAccountId(v int64) *ResetLogShipperRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ResetLogShipperRequest) SetTtl(v int32) *ResetLogShipperRequest {
	s.Ttl = &v
	return s
}

func (s *ResetLogShipperRequest) Validate() error {
	if s.LogMetaList != nil {
		for _, item := range s.LogMetaList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ResetLogShipperRequestLogMetaList struct {
	// The Logstore to be configured.
	//
	// > You can call the [DescribeLogMeta](~~DescribeLogMeta~~) operation to obtain the value of this parameter.
	//
	// example:
	//
	// sas-security-log
	ConfigLogStore *string `json:"ConfigLogStore,omitempty" xml:"ConfigLogStore,omitempty"`
	// The retention period of data in the hot storage tier of the Logstore.
	//
	// > The value must be greater than or equal to 7 days and less than the log retention period. Specifying the retention period of data in the hot storage tier for a single Logstore overrides the global settings.
	//
	// example:
	//
	// 7
	HotTtl *int32 `json:"HotTtl,omitempty" xml:"HotTtl,omitempty"`
	// The current enabling status. Valid values:
	//
	// - **disabled**: Disabled.
	//
	// - **enabled**: Enabled.
	//
	// example:
	//
	// enabled
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The log retention period of the Logstore in days.
	//
	// > Specifying the log retention period for a single Logstore overrides the global settings.
	//
	// example:
	//
	// 60
	Ttl *int32 `json:"Ttl,omitempty" xml:"Ttl,omitempty"`
}

func (s ResetLogShipperRequestLogMetaList) String() string {
	return dara.Prettify(s)
}

func (s ResetLogShipperRequestLogMetaList) GoString() string {
	return s.String()
}

func (s *ResetLogShipperRequestLogMetaList) GetConfigLogStore() *string {
	return s.ConfigLogStore
}

func (s *ResetLogShipperRequestLogMetaList) GetHotTtl() *int32 {
	return s.HotTtl
}

func (s *ResetLogShipperRequestLogMetaList) GetStatus() *string {
	return s.Status
}

func (s *ResetLogShipperRequestLogMetaList) GetTtl() *int32 {
	return s.Ttl
}

func (s *ResetLogShipperRequestLogMetaList) SetConfigLogStore(v string) *ResetLogShipperRequestLogMetaList {
	s.ConfigLogStore = &v
	return s
}

func (s *ResetLogShipperRequestLogMetaList) SetHotTtl(v int32) *ResetLogShipperRequestLogMetaList {
	s.HotTtl = &v
	return s
}

func (s *ResetLogShipperRequestLogMetaList) SetStatus(v string) *ResetLogShipperRequestLogMetaList {
	s.Status = &v
	return s
}

func (s *ResetLogShipperRequestLogMetaList) SetTtl(v int32) *ResetLogShipperRequestLogMetaList {
	s.Ttl = &v
	return s
}

func (s *ResetLogShipperRequestLogMetaList) Validate() error {
	return dara.Validate(s)
}
