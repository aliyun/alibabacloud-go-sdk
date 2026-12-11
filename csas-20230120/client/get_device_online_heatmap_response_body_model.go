// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetDeviceOnlineHeatmapResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetDeviceOnlineDetails(v []*GetDeviceOnlineHeatmapResponseBodyDeviceOnlineDetails) *GetDeviceOnlineHeatmapResponseBody
	GetDeviceOnlineDetails() []*GetDeviceOnlineHeatmapResponseBodyDeviceOnlineDetails
	SetDeviceOnlineHeatmap(v [][]*int64) *GetDeviceOnlineHeatmapResponseBody
	GetDeviceOnlineHeatmap() [][]*int64
	SetRequestId(v string) *GetDeviceOnlineHeatmapResponseBody
	GetRequestId() *string
}

type GetDeviceOnlineHeatmapResponseBody struct {
	// The minute-level heartbeat details of the user endpoint device, sorted in ascending order by minute timestamp. A maximum of one record is retained per minute for the same device. Some online minutes may only have heatmap ticks without heartbeat details. An empty array is returned if no heartbeat details exist within the query range.
	DeviceOnlineDetails []*GetDeviceOnlineHeatmapResponseBodyDeviceOnlineDetails `json:"DeviceOnlineDetails,omitempty" xml:"DeviceOnlineDetails,omitempty" type:"Repeated"`
	// The distribution of online periods.
	DeviceOnlineHeatmap [][]*int64 `json:"DeviceOnlineHeatmap,omitempty" xml:"DeviceOnlineHeatmap,omitempty" type:"Repeated"`
	// The ID of the request.
	//
	// example:
	//
	// D6707286-A50E-57B1-B2CF-EFAC59E850D8
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s GetDeviceOnlineHeatmapResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetDeviceOnlineHeatmapResponseBody) GoString() string {
	return s.String()
}

func (s *GetDeviceOnlineHeatmapResponseBody) GetDeviceOnlineDetails() []*GetDeviceOnlineHeatmapResponseBodyDeviceOnlineDetails {
	return s.DeviceOnlineDetails
}

func (s *GetDeviceOnlineHeatmapResponseBody) GetDeviceOnlineHeatmap() [][]*int64 {
	return s.DeviceOnlineHeatmap
}

func (s *GetDeviceOnlineHeatmapResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetDeviceOnlineHeatmapResponseBody) SetDeviceOnlineDetails(v []*GetDeviceOnlineHeatmapResponseBodyDeviceOnlineDetails) *GetDeviceOnlineHeatmapResponseBody {
	s.DeviceOnlineDetails = v
	return s
}

func (s *GetDeviceOnlineHeatmapResponseBody) SetDeviceOnlineHeatmap(v [][]*int64) *GetDeviceOnlineHeatmapResponseBody {
	s.DeviceOnlineHeatmap = v
	return s
}

func (s *GetDeviceOnlineHeatmapResponseBody) SetRequestId(v string) *GetDeviceOnlineHeatmapResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetDeviceOnlineHeatmapResponseBody) Validate() error {
	if s.DeviceOnlineDetails != nil {
		for _, item := range s.DeviceOnlineDetails {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetDeviceOnlineHeatmapResponseBodyDeviceOnlineDetails struct {
	// The status of the endpoint client. Valid values:
	//
	// - **Online**: The client is online.
	//
	// - **Offline**: The client is offline.
	//
	// The online tick for the device in the heatmap may still be present when a device heartbeat is received.
	//
	// example:
	//
	// Online
	AppStatus *string `json:"AppStatus,omitempty" xml:"AppStatus,omitempty"`
	// The version number of the SASE endpoint client.
	//
	// example:
	//
	// 4.8.0
	AppVersion *string `json:"AppVersion,omitempty" xml:"AppVersion,omitempty"`
	// The status of the client auto-login feature. Valid values:
	//
	// - **Enabled**: In effect.
	//
	// - **Disabled**: Not in effect.
	//
	// - **Unprovisioned**: Not provisioned.
	//
	// example:
	//
	// Disabled
	AutoLoginStatus *string `json:"AutoLoginStatus,omitempty" xml:"AutoLoginStatus,omitempty"`
	// The ID of the user endpoint device associated with the heartbeat for the minute.
	//
	// example:
	//
	// 2987b3e0-8108-2f99-4d18-3b4f1c1****
	DevTag *string `json:"DevTag,omitempty" xml:"DevTag,omitempty"`
	// The operating system type of the user endpoint device.
	//
	// example:
	//
	// windows
	DevType *string `json:"DevType,omitempty" xml:"DevType,omitempty"`
	// The status of the data loss prevention (DLP) feature. Valid values:
	//
	// - **Enabled**: In effect.
	//
	// - **Disabled**: Not in effect.
	//
	// - **Unprovisioned**: Not provisioned.
	//
	// - **Unauthorized**: Not authorized.
	//
	// example:
	//
	// Enabled
	DlpStatus *string `json:"DlpStatus,omitempty" xml:"DlpStatus,omitempty"`
	// The status of the anti-intrusion feature. Valid values:
	//
	// - **Enabled**: In effect.
	//
	// - **Disabled**: Not in effect. This value is also returned when the online status of endpoint protection cannot be obtained.
	//
	// example:
	//
	// Disabled
	EdrStatus *string `json:"EdrStatus,omitempty" xml:"EdrStatus,omitempty"`
	// The hostname of the user endpoint device.
	//
	// example:
	//
	// DESKTOP-01
	Hostname *string `json:"Hostname,omitempty" xml:"Hostname,omitempty"`
	// The status of the Internet access feature. Valid values:
	//
	// - **Enabled**: In effect.
	//
	// - **Disabled**: Not in effect.
	//
	// - **Unprovisioned**: Not provisioned.
	//
	// example:
	//
	// Disabled
	IaStatus *string `json:"IaStatus,omitempty" xml:"IaStatus,omitempty"`
	// The UNIX millisecond timestamp of the start of the minute. Online records are grouped into the query date based on UTC+8.
	//
	// example:
	//
	// 1786239000000
	MinuteTs *int64 `json:"MinuteTs,omitempty" xml:"MinuteTs,omitempty"`
	// The status of the network access control (NAC) feature. Valid values:
	//
	// - **Enabled**: In effect.
	//
	// - **Disabled**: Not in effect.
	//
	// - **Unprovisioned**: Not provisioned.
	//
	// example:
	//
	// Enabled
	NacStatus *string `json:"NacStatus,omitempty" xml:"NacStatus,omitempty"`
	// The status of the private network access feature. Valid values:
	//
	// - **Enabled**: In effect.
	//
	// - **Disabled**: Not in effect.
	//
	// - **Unprovisioned**: Not provisioned.
	//
	// example:
	//
	// Enabled
	PaStatus *string `json:"PaStatus,omitempty" xml:"PaStatus,omitempty"`
	// The ID of the SASE user associated with the heartbeat for the minute.
	//
	// example:
	//
	// su_e8f218fb171edd167c2ad917d21f53148bdefc510ca1f3c3cc0249d3643d****
	SaseUserId *string `json:"SaseUserId,omitempty" xml:"SaseUserId,omitempty"`
	// The CPU utilization, represented as a decimal from 0 to 1, with up to four decimal places. For example, 0.1429 indicates 14.29%. No value is available if no valid proportion is collected.
	//
	// example:
	//
	// 0.1429
	UsedCpu *float64 `json:"UsedCpu,omitempty" xml:"UsedCpu,omitempty"`
	// The memory utilization, represented as a decimal from 0 to 1, with up to four decimal places. For example, 0.5313 indicates 53.13%. No value is available if no valid proportion is collected.
	//
	// example:
	//
	// 0.5313
	UsedMemory *float64 `json:"UsedMemory,omitempty" xml:"UsedMemory,omitempty"`
	// The username associated with the heartbeat for the minute.
	//
	// example:
	//
	// Mr. Wang
	Username *string `json:"Username,omitempty" xml:"Username,omitempty"`
}

func (s GetDeviceOnlineHeatmapResponseBodyDeviceOnlineDetails) String() string {
	return dara.Prettify(s)
}

func (s GetDeviceOnlineHeatmapResponseBodyDeviceOnlineDetails) GoString() string {
	return s.String()
}

func (s *GetDeviceOnlineHeatmapResponseBodyDeviceOnlineDetails) GetAppStatus() *string {
	return s.AppStatus
}

func (s *GetDeviceOnlineHeatmapResponseBodyDeviceOnlineDetails) GetAppVersion() *string {
	return s.AppVersion
}

func (s *GetDeviceOnlineHeatmapResponseBodyDeviceOnlineDetails) GetAutoLoginStatus() *string {
	return s.AutoLoginStatus
}

func (s *GetDeviceOnlineHeatmapResponseBodyDeviceOnlineDetails) GetDevTag() *string {
	return s.DevTag
}

func (s *GetDeviceOnlineHeatmapResponseBodyDeviceOnlineDetails) GetDevType() *string {
	return s.DevType
}

func (s *GetDeviceOnlineHeatmapResponseBodyDeviceOnlineDetails) GetDlpStatus() *string {
	return s.DlpStatus
}

func (s *GetDeviceOnlineHeatmapResponseBodyDeviceOnlineDetails) GetEdrStatus() *string {
	return s.EdrStatus
}

func (s *GetDeviceOnlineHeatmapResponseBodyDeviceOnlineDetails) GetHostname() *string {
	return s.Hostname
}

func (s *GetDeviceOnlineHeatmapResponseBodyDeviceOnlineDetails) GetIaStatus() *string {
	return s.IaStatus
}

func (s *GetDeviceOnlineHeatmapResponseBodyDeviceOnlineDetails) GetMinuteTs() *int64 {
	return s.MinuteTs
}

func (s *GetDeviceOnlineHeatmapResponseBodyDeviceOnlineDetails) GetNacStatus() *string {
	return s.NacStatus
}

func (s *GetDeviceOnlineHeatmapResponseBodyDeviceOnlineDetails) GetPaStatus() *string {
	return s.PaStatus
}

func (s *GetDeviceOnlineHeatmapResponseBodyDeviceOnlineDetails) GetSaseUserId() *string {
	return s.SaseUserId
}

func (s *GetDeviceOnlineHeatmapResponseBodyDeviceOnlineDetails) GetUsedCpu() *float64 {
	return s.UsedCpu
}

func (s *GetDeviceOnlineHeatmapResponseBodyDeviceOnlineDetails) GetUsedMemory() *float64 {
	return s.UsedMemory
}

func (s *GetDeviceOnlineHeatmapResponseBodyDeviceOnlineDetails) GetUsername() *string {
	return s.Username
}

func (s *GetDeviceOnlineHeatmapResponseBodyDeviceOnlineDetails) SetAppStatus(v string) *GetDeviceOnlineHeatmapResponseBodyDeviceOnlineDetails {
	s.AppStatus = &v
	return s
}

func (s *GetDeviceOnlineHeatmapResponseBodyDeviceOnlineDetails) SetAppVersion(v string) *GetDeviceOnlineHeatmapResponseBodyDeviceOnlineDetails {
	s.AppVersion = &v
	return s
}

func (s *GetDeviceOnlineHeatmapResponseBodyDeviceOnlineDetails) SetAutoLoginStatus(v string) *GetDeviceOnlineHeatmapResponseBodyDeviceOnlineDetails {
	s.AutoLoginStatus = &v
	return s
}

func (s *GetDeviceOnlineHeatmapResponseBodyDeviceOnlineDetails) SetDevTag(v string) *GetDeviceOnlineHeatmapResponseBodyDeviceOnlineDetails {
	s.DevTag = &v
	return s
}

func (s *GetDeviceOnlineHeatmapResponseBodyDeviceOnlineDetails) SetDevType(v string) *GetDeviceOnlineHeatmapResponseBodyDeviceOnlineDetails {
	s.DevType = &v
	return s
}

func (s *GetDeviceOnlineHeatmapResponseBodyDeviceOnlineDetails) SetDlpStatus(v string) *GetDeviceOnlineHeatmapResponseBodyDeviceOnlineDetails {
	s.DlpStatus = &v
	return s
}

func (s *GetDeviceOnlineHeatmapResponseBodyDeviceOnlineDetails) SetEdrStatus(v string) *GetDeviceOnlineHeatmapResponseBodyDeviceOnlineDetails {
	s.EdrStatus = &v
	return s
}

func (s *GetDeviceOnlineHeatmapResponseBodyDeviceOnlineDetails) SetHostname(v string) *GetDeviceOnlineHeatmapResponseBodyDeviceOnlineDetails {
	s.Hostname = &v
	return s
}

func (s *GetDeviceOnlineHeatmapResponseBodyDeviceOnlineDetails) SetIaStatus(v string) *GetDeviceOnlineHeatmapResponseBodyDeviceOnlineDetails {
	s.IaStatus = &v
	return s
}

func (s *GetDeviceOnlineHeatmapResponseBodyDeviceOnlineDetails) SetMinuteTs(v int64) *GetDeviceOnlineHeatmapResponseBodyDeviceOnlineDetails {
	s.MinuteTs = &v
	return s
}

func (s *GetDeviceOnlineHeatmapResponseBodyDeviceOnlineDetails) SetNacStatus(v string) *GetDeviceOnlineHeatmapResponseBodyDeviceOnlineDetails {
	s.NacStatus = &v
	return s
}

func (s *GetDeviceOnlineHeatmapResponseBodyDeviceOnlineDetails) SetPaStatus(v string) *GetDeviceOnlineHeatmapResponseBodyDeviceOnlineDetails {
	s.PaStatus = &v
	return s
}

func (s *GetDeviceOnlineHeatmapResponseBodyDeviceOnlineDetails) SetSaseUserId(v string) *GetDeviceOnlineHeatmapResponseBodyDeviceOnlineDetails {
	s.SaseUserId = &v
	return s
}

func (s *GetDeviceOnlineHeatmapResponseBodyDeviceOnlineDetails) SetUsedCpu(v float64) *GetDeviceOnlineHeatmapResponseBodyDeviceOnlineDetails {
	s.UsedCpu = &v
	return s
}

func (s *GetDeviceOnlineHeatmapResponseBodyDeviceOnlineDetails) SetUsedMemory(v float64) *GetDeviceOnlineHeatmapResponseBodyDeviceOnlineDetails {
	s.UsedMemory = &v
	return s
}

func (s *GetDeviceOnlineHeatmapResponseBodyDeviceOnlineDetails) SetUsername(v string) *GetDeviceOnlineHeatmapResponseBodyDeviceOnlineDetails {
	s.Username = &v
	return s
}

func (s *GetDeviceOnlineHeatmapResponseBodyDeviceOnlineDetails) Validate() error {
	return dara.Validate(s)
}
