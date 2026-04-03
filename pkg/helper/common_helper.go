package helper

import (
	"fmt"
	"os"
	"strings"

	"github.com/sirupsen/logrus"
	corev1 "k8s.io/api/core/v1"
)

type DnsDetail struct {
	Cname   string
	Target  string
	Type    string
	Zone    string
	Project string
}

func GetDnsDetails(ns *corev1.Namespace) *DnsDetail {
	dns := &DnsDetail{}
	dnsBase := ""
	if v, ok := ns.Annotations["app.01cloud.io/dns_base"]; ok {
		dnsBase = strings.TrimSuffix(v, ".")
	}
	dns.Cname = fmt.Sprintf("%s.%s", ns.Name, dnsBase)

	if v, ok := ns.Annotations["app.01cloud.io/dns_target"]; ok {
		dns.Target = strings.TrimSuffix(v, ".")
	}
	dns.Zone = os.Getenv("ZONE_NAME")
	dns.Type = "CNAME"
	if v, ok := ns.Annotations["app.01cloud.io/dns_type"]; ok {
		dns.Type = v
	}
	dns.Project = os.Getenv("GCLOUD_PROJECT")
	if dns.Cname == "" || dns.Target == "" || dns.Zone == "" {
		logrus.Errorf("not valid dns - cname:%q target:%q zone:%q project:%q",
			dns.Cname, dns.Target, dns.Zone, dns.Project)
		return nil
	}
	return dns
}
