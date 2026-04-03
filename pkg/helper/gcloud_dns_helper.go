package helper

import (
	"context"

	"github.com/sirupsen/logrus"
	"google.golang.org/api/dns/v1"
)

type Interface interface {
	CreateDnsRecord(*DnsDetail)
	DeleteDnsRecord(*DnsDetail)
}

type DnsClient struct {
	GcloudDnsService *dns.Service
}

func (dnsClient *DnsClient) CreateDnsRecord(dnsDetail *DnsDetail) {
	if dnsClient == nil || dnsClient.GcloudDnsService == nil {
		logrus.Error("CreateDnsRecord: GCP dns client is nil, check GCP credentials")
		return
	}

	targetArr := []string{dnsDetail.Target}

	recordList, err := dnsClient.GcloudDnsService.ResourceRecordSets.
		List(dnsDetail.Project, dnsDetail.Zone).
		Type(dnsDetail.Type).
		Name(dnsDetail.Cname).
		Do()

	if err != nil {
		logrus.Errorf("CreateDnsRecord: failed to list records cname:%q zone:%q : %v",
			dnsDetail.Cname, dnsDetail.Zone, err)
		return
	}

	if len(recordList.Rrsets) > 0 {
		logrus.Infof("CreateDnsRecord: record already exists cname:%s, skipping", dnsDetail.Cname)
		return
	}

	addition := []*dns.ResourceRecordSet{{
		Ttl:     14400,
		Type:    dnsDetail.Type,
		Name:    dnsDetail.Cname,
		Rrdatas: targetArr,
	}}

	change, err := dnsClient.GcloudDnsService.Changes.Create(
		dnsDetail.Project,
		dnsDetail.Zone,
		&dns.Change{Additions: addition},
	).Do()

	if err != nil {
		logrus.Errorf("CreateDnsRecord: failed to create record cname:%q target:%q zone:%q : %v",
			dnsDetail.Cname, dnsDetail.Target, dnsDetail.Zone, err)
		return
	}

	logrus.Infof("CreateDnsRecord: successfully created record id:%s cname:%s status:%s",
		change.Id, dnsDetail.Cname, change.Status)
}

func (dnsClient *DnsClient) DeleteDnsRecord(dnsDetail *DnsDetail) {
	if dnsClient == nil || dnsClient.GcloudDnsService == nil {
		logrus.Error("DeleteDnsRecord: GCP dns client is nil, check GCP credentials")
		return
	}

	targetArr := []string{dnsDetail.Target}

	recordList, err := dnsClient.GcloudDnsService.ResourceRecordSets.
		List(dnsDetail.Project, dnsDetail.Zone).
		Type(dnsDetail.Type).
		Name(dnsDetail.Cname).
		Do()

	if err != nil {
		logrus.Errorf("DeleteDnsRecord: failed to list records cname:%q zone:%q : %v",
			dnsDetail.Cname, dnsDetail.Zone, err)
		return
	}

	if len(recordList.Rrsets) == 0 {
		logrus.Warnf("DeleteDnsRecord: no records found for cname:%q zone:%q, skipping",
			dnsDetail.Cname, dnsDetail.Zone)
		return
	}

	deletion := []*dns.ResourceRecordSet{{
		Ttl:     14400,
		Type:    dnsDetail.Type,
		Name:    dnsDetail.Cname,
		Rrdatas: targetArr,
	}}

	change, err := dnsClient.GcloudDnsService.Changes.Create(
		dnsDetail.Project,
		dnsDetail.Zone,
		&dns.Change{Deletions: deletion},
	).Do()

	if err != nil {
		logrus.Errorf("DeleteDnsRecord: failed to delete record cname:%q zone:%q : %v",
			dnsDetail.Cname, dnsDetail.Zone, err)
		return
	}

	logrus.Infof("DeleteDnsRecord: successfully deleted record id:%s cname:%s status:%s",
		change.Id, dnsDetail.Cname, change.Status)
}

func New() *DnsClient {
	client := &DnsClient{}
	client.CreateDnsClient()
	// return nil if service failed to initialize so callers can check
	if client.GcloudDnsService == nil {
		logrus.Error("New: failed to initialize GCP dns client")
		return nil
	}
	return client
}

func (dnsClient *DnsClient) CreateDnsClient() {
	ctx := context.Background()
	var err error

	dnsClient.GcloudDnsService, err = dns.NewService(ctx)
	if err != nil {
		logrus.Errorf("CreateDnsClient: could not create GCP dns client: %v", err)
		dnsClient.GcloudDnsService = nil
	}
}
