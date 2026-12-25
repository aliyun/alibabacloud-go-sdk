// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSiteMonitorExecutionPackageResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *DescribeSiteMonitorExecutionPackageResponseBodyData) *DescribeSiteMonitorExecutionPackageResponseBody
	GetData() *DescribeSiteMonitorExecutionPackageResponseBodyData
	SetRequestId(v string) *DescribeSiteMonitorExecutionPackageResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DescribeSiteMonitorExecutionPackageResponseBody
	GetSuccess() *bool
}

type DescribeSiteMonitorExecutionPackageResponseBody struct {
	// The data returned for the packet capture query, which includes a list of download links for the packet capture files.
	Data *DescribeSiteMonitorExecutionPackageResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The ID of the request, which is used to troubleshoot issues.
	//
	// example:
	//
	// A701C2B3-945D-472A-93CB-5EF617D890AB
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the API request was processed successfully. A value of true indicates success, and a value of false indicates failure. The download links for the packet capture files are returned in Data.Urls.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s DescribeSiteMonitorExecutionPackageResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeSiteMonitorExecutionPackageResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeSiteMonitorExecutionPackageResponseBody) GetData() *DescribeSiteMonitorExecutionPackageResponseBodyData {
	return s.Data
}

func (s *DescribeSiteMonitorExecutionPackageResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeSiteMonitorExecutionPackageResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DescribeSiteMonitorExecutionPackageResponseBody) SetData(v *DescribeSiteMonitorExecutionPackageResponseBodyData) *DescribeSiteMonitorExecutionPackageResponseBody {
	s.Data = v
	return s
}

func (s *DescribeSiteMonitorExecutionPackageResponseBody) SetRequestId(v string) *DescribeSiteMonitorExecutionPackageResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeSiteMonitorExecutionPackageResponseBody) SetSuccess(v bool) *DescribeSiteMonitorExecutionPackageResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeSiteMonitorExecutionPackageResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeSiteMonitorExecutionPackageResponseBodyData struct {
	// The list of download links for the packet capture files.
	Urls []*DescribeSiteMonitorExecutionPackageResponseBodyDataUrls `json:"Urls,omitempty" xml:"Urls,omitempty" type:"Repeated"`
}

func (s DescribeSiteMonitorExecutionPackageResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s DescribeSiteMonitorExecutionPackageResponseBodyData) GoString() string {
	return s.String()
}

func (s *DescribeSiteMonitorExecutionPackageResponseBodyData) GetUrls() []*DescribeSiteMonitorExecutionPackageResponseBodyDataUrls {
	return s.Urls
}

func (s *DescribeSiteMonitorExecutionPackageResponseBodyData) SetUrls(v []*DescribeSiteMonitorExecutionPackageResponseBodyDataUrls) *DescribeSiteMonitorExecutionPackageResponseBodyData {
	s.Urls = v
	return s
}

func (s *DescribeSiteMonitorExecutionPackageResponseBodyData) Validate() error {
	if s.Urls != nil {
		for _, item := range s.Urls {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeSiteMonitorExecutionPackageResponseBodyDataUrls struct {
	// The download link for the packet capture file.
	//
	// example:
	//
	// https://packet-download.docs.example.com/site-monitor/execution.pcap
	Url *string `json:"Url,omitempty" xml:"Url,omitempty"`
}

func (s DescribeSiteMonitorExecutionPackageResponseBodyDataUrls) String() string {
	return dara.Prettify(s)
}

func (s DescribeSiteMonitorExecutionPackageResponseBodyDataUrls) GoString() string {
	return s.String()
}

func (s *DescribeSiteMonitorExecutionPackageResponseBodyDataUrls) GetUrl() *string {
	return s.Url
}

func (s *DescribeSiteMonitorExecutionPackageResponseBodyDataUrls) SetUrl(v string) *DescribeSiteMonitorExecutionPackageResponseBodyDataUrls {
	s.Url = &v
	return s
}

func (s *DescribeSiteMonitorExecutionPackageResponseBodyDataUrls) Validate() error {
	return dara.Validate(s)
}
