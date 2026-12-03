// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeVulDetailsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCves(v []*DescribeVulDetailsResponseBodyCves) *DescribeVulDetailsResponseBody
	GetCves() []*DescribeVulDetailsResponseBodyCves
	SetRequestId(v string) *DescribeVulDetailsResponseBody
	GetRequestId() *string
}

type DescribeVulDetailsResponseBody struct {
	// The array of vulnerability details.
	Cves []*DescribeVulDetailsResponseBodyCves `json:"Cves,omitempty" xml:"Cves,omitempty" type:"Repeated"`
	// The request ID.
	//
	// example:
	//
	// 1CBAFFAB-B697-4049-A9B1-67E1FC5F****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DescribeVulDetailsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeVulDetailsResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeVulDetailsResponseBody) GetCves() []*DescribeVulDetailsResponseBodyCves {
	return s.Cves
}

func (s *DescribeVulDetailsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeVulDetailsResponseBody) SetCves(v []*DescribeVulDetailsResponseBodyCves) *DescribeVulDetailsResponseBody {
	s.Cves = v
	return s
}

func (s *DescribeVulDetailsResponseBody) SetRequestId(v string) *DescribeVulDetailsResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeVulDetailsResponseBody) Validate() error {
	if s.Cves != nil {
		for _, item := range s.Cves {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeVulDetailsResponseBodyCves struct {
	// The CVE ID.
	//
	// example:
	//
	// CVE-2017-6***
	CveId *string `json:"CveId,omitempty" xml:"CveId,omitempty"`
	// The Common Vulnerability Scoring System (CVSS) score of the vulnerability, which evaluates the severity of the vulnerability. A higher score indicates a more severe vulnerability. Valid values: 0 to 10.
	//
	// example:
	//
	// 9.1
	CvssScore *string `json:"CvssScore,omitempty" xml:"CvssScore,omitempty"`
	// The vulnerability summary.
	//
	// example:
	//
	// This update makes quality improvements to the servicing stack, which is the component that installs Windows updates. Servicing stack updates (SSUs) ensure that you have a robust and reliable servicing stack so that your devices can receive and install Microsoft updates
	Summary *string `json:"Summary,omitempty" xml:"Summary,omitempty"`
	// The vulnerability title.
	//
	// example:
	//
	// 2021-05 Servicing Stack Update for Windows Server 2019 for x64-based Systems (KB5003243)
	Title *string `json:"Title,omitempty" xml:"Title,omitempty"`
}

func (s DescribeVulDetailsResponseBodyCves) String() string {
	return dara.Prettify(s)
}

func (s DescribeVulDetailsResponseBodyCves) GoString() string {
	return s.String()
}

func (s *DescribeVulDetailsResponseBodyCves) GetCveId() *string {
	return s.CveId
}

func (s *DescribeVulDetailsResponseBodyCves) GetCvssScore() *string {
	return s.CvssScore
}

func (s *DescribeVulDetailsResponseBodyCves) GetSummary() *string {
	return s.Summary
}

func (s *DescribeVulDetailsResponseBodyCves) GetTitle() *string {
	return s.Title
}

func (s *DescribeVulDetailsResponseBodyCves) SetCveId(v string) *DescribeVulDetailsResponseBodyCves {
	s.CveId = &v
	return s
}

func (s *DescribeVulDetailsResponseBodyCves) SetCvssScore(v string) *DescribeVulDetailsResponseBodyCves {
	s.CvssScore = &v
	return s
}

func (s *DescribeVulDetailsResponseBodyCves) SetSummary(v string) *DescribeVulDetailsResponseBodyCves {
	s.Summary = &v
	return s
}

func (s *DescribeVulDetailsResponseBodyCves) SetTitle(v string) *DescribeVulDetailsResponseBodyCves {
	s.Title = &v
	return s
}

func (s *DescribeVulDetailsResponseBodyCves) Validate() error {
	return dara.Validate(s)
}
