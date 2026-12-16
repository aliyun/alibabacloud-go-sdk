// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDetectHttpApiConflictsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DetectHttpApiConflictsResponseBody
	GetCode() *string
	SetData(v *DetectHttpApiConflictsResponseBodyData) *DetectHttpApiConflictsResponseBody
	GetData() *DetectHttpApiConflictsResponseBodyData
	SetMessage(v string) *DetectHttpApiConflictsResponseBody
	GetMessage() *string
	SetRequestId(v string) *DetectHttpApiConflictsResponseBody
	GetRequestId() *string
}

type DetectHttpApiConflictsResponseBody struct {
	// The request status code. Ok indicates a successful call. To check whether conflicts are detected, view data.items.
	//
	// example:
	//
	// Ok
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The conflict detection result. You can use items to find existing resources that conflict with the detection target by domain name.
	//
	// example:
	//
	// {"items":[{"domainInfo":{"domainId":"d-cr62ts5lhtglnum***","name":"api.example.com"},"conflicts":[{"resourceType":"HttpApiRoute","resourceId":"api-crdclqllhtggm***","resourceName":"order-service","routeInfo":{"routeId":"hr-cr82undlhtgrp6a***","name":"list-orders"},"details":[{"level":"Critical","conflictingMatch":{"match":{"path":{"type":"Exact","value":"/orders"},"methods":["GET"],"ignoreUriCase":false}},"detectedMatch":{"match":{"path":{"type":"Exact","value":"/orders"},"methods":["GET"],"ignoreUriCase":false}}}]}]}]}
	Data *DetectHttpApiConflictsResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The request-level error message, which can be used to locate the cause when a call fails.
	//
	// example:
	//
	// parameter routeId or restApiConfig should not be empty.
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The unique identifier of the request, which can be used to troubleshoot call issues.
	//
	// example:
	//
	// 393E2630-DBE7-5221-AB35-9E740675491A
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s DetectHttpApiConflictsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DetectHttpApiConflictsResponseBody) GoString() string {
	return s.String()
}

func (s *DetectHttpApiConflictsResponseBody) GetCode() *string {
	return s.Code
}

func (s *DetectHttpApiConflictsResponseBody) GetData() *DetectHttpApiConflictsResponseBodyData {
	return s.Data
}

func (s *DetectHttpApiConflictsResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DetectHttpApiConflictsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DetectHttpApiConflictsResponseBody) SetCode(v string) *DetectHttpApiConflictsResponseBody {
	s.Code = &v
	return s
}

func (s *DetectHttpApiConflictsResponseBody) SetData(v *DetectHttpApiConflictsResponseBodyData) *DetectHttpApiConflictsResponseBody {
	s.Data = v
	return s
}

func (s *DetectHttpApiConflictsResponseBody) SetMessage(v string) *DetectHttpApiConflictsResponseBody {
	s.Message = &v
	return s
}

func (s *DetectHttpApiConflictsResponseBody) SetRequestId(v string) *DetectHttpApiConflictsResponseBody {
	s.RequestId = &v
	return s
}

func (s *DetectHttpApiConflictsResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DetectHttpApiConflictsResponseBodyData struct {
	// The list of conflicts grouped by domain name. Each group lists the resources and rules that conflict under the domain name.
	//
	// example:
	//
	// [{"domainInfo":{"domainId":"d-cr62ts5lhtglnum***","name":"api.example.com"},"conflicts":[{"resourceType":"HttpApiRoute","resourceId":"api-crdclqllhtggm***","resourceName":"order-service","routeInfo":{"routeId":"hr-cr82undlhtgrp6a***","name":"list-orders"},"details":[{"level":"Critical","conflictingMatch":{"match":{"path":{"type":"Exact","value":"/orders"},"methods":["GET"],"ignoreUriCase":false}},"detectedMatch":{"match":{"path":{"type":"Exact","value":"/orders"},"methods":["GET"],"ignoreUriCase":false}}}]}]}]
	Items []*ApiRouteConflictInfo `json:"items,omitempty" xml:"items,omitempty" type:"Repeated"`
}

func (s DetectHttpApiConflictsResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s DetectHttpApiConflictsResponseBodyData) GoString() string {
	return s.String()
}

func (s *DetectHttpApiConflictsResponseBodyData) GetItems() []*ApiRouteConflictInfo {
	return s.Items
}

func (s *DetectHttpApiConflictsResponseBodyData) SetItems(v []*ApiRouteConflictInfo) *DetectHttpApiConflictsResponseBodyData {
	s.Items = v
	return s
}

func (s *DetectHttpApiConflictsResponseBodyData) Validate() error {
	if s.Items != nil {
		for _, item := range s.Items {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
