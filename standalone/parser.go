package main

import (
	"strconv"
	"strings"

	"ec2viewer/model"
)

// parseOutput parses the awsctrl output text and converts it into instance information
func parseOutput(output string) []model.Instance {
	var result []model.Instance
	lines := strings.Split(output, "\n")
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if !strings.HasPrefix(trimmed, "ID:") {
			continue
		}
		inst := parseInstanceLine(trimmed)
		if inst.ID != "" {
			result = append(result, inst)
		}
	}
	return result
}

// parseInstanceLine parses a single line of instance information
// Input format: "ID: <id>,  <status>, <type>, <privateIP>, <publicIP>  <TagKey>: <TagVal>  ..."
func parseInstanceLine(line string) model.Instance {
	line = strings.TrimPrefix(line, "ID: ")

	parts := strings.SplitN(line, ", ", 5)
	if len(parts) < 5 {
		return model.Instance{}
	}

	id := strings.TrimSpace(parts[0])
	status := strings.TrimSpace(parts[1])
	instanceType := strings.TrimSpace(parts[2])
	privateIP := strings.TrimSpace(parts[3])
	lastPart := parts[4]

	publicIP := lastPart
	name := ""

	// Separate the tag portion after publicIP (tags are delimited by "  ")
	tagIdx := strings.Index(lastPart, "  ")
	if tagIdx >= 0 {
		publicIP = strings.TrimSpace(lastPart[:tagIdx])
		tagStr := lastPart[tagIdx:]
		tagEntries := strings.Split(tagStr, "  ")
		for _, entry := range tagEntries {
			entry = strings.TrimSpace(entry)
			if entry == "" {
				continue
			}
			if kv := strings.SplitN(entry, ": ", 2); len(kv) == 2 {
				if strings.TrimSpace(kv[0]) == "Name" {
					name = strings.TrimSpace(kv[1])
				}
			}
		}
	} else {
		publicIP = strings.TrimSpace(publicIP)
	}

	return model.Instance{
		ID:           id,
		Status:       status,
		InstanceType: instanceType,
		PrivateIP:    privateIP,
		PublicIP:     publicIP,
		Name:         name,
	}
}

// parseCostOutput parses the output of "awsctrl -c cost ..." into per-service
// cost entries and a grand total.
// Expected lines look like:
//
//	Time Period: 2026-10-01 - 2026-10-17
//	Service: Amazon EC2, Amount: 12.340000
//	Total: 123.450000
func parseCostOutput(output string) ([]model.CostEntry, float64) {
	var entries []model.CostEntry
	var total float64

	lines := strings.Split(output, "\n")
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(trimmed, "Service:"):
			rest := strings.TrimPrefix(trimmed, "Service:")
			parts := strings.SplitN(rest, ", Amount:", 2)
			if len(parts) != 2 {
				continue
			}
			service := strings.TrimSpace(parts[0])
			amount := strings.TrimSpace(parts[1])
			entries = append(entries, model.CostEntry{Service: service, Amount: amount})
		case strings.HasPrefix(trimmed, "Total:"):
			amountStr := strings.TrimSpace(strings.TrimPrefix(trimmed, "Total:"))
			if v, err := strconv.ParseFloat(amountStr, 64); err == nil {
				total = v
			}
		}
	}
	return entries, total
}

// parseInstanceDetail parses the output of "awsctrl -c detail -t EC2 -i ..."
// into an InstanceDetail. Expected lines look like:
//
//	InstanceId: i-0123456789abcdef0
//	VpcId: vpc-xxxx
//	SubnetId: subnet-xxxx
//	SecurityGroup: sg-xxxx (web-sg)
//	Tag: Name=myserver
func parseInstanceDetail(output string) model.InstanceDetail {
	var detail model.InstanceDetail

	lines := strings.Split(output, "\n")
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(trimmed, "InstanceId:"):
			detail.InstanceId = strings.TrimSpace(strings.TrimPrefix(trimmed, "InstanceId:"))
		case strings.HasPrefix(trimmed, "VpcId:"):
			detail.VpcId = strings.TrimSpace(strings.TrimPrefix(trimmed, "VpcId:"))
		case strings.HasPrefix(trimmed, "SubnetId:"):
			detail.SubnetId = strings.TrimSpace(strings.TrimPrefix(trimmed, "SubnetId:"))
		case strings.HasPrefix(trimmed, "SecurityGroup:"):
			sg := strings.TrimSpace(strings.TrimPrefix(trimmed, "SecurityGroup:"))
			if sg != "" {
				detail.SecurityGroups = append(detail.SecurityGroups, sg)
			}
		case strings.HasPrefix(trimmed, "Tag:"):
			kv := strings.TrimSpace(strings.TrimPrefix(trimmed, "Tag:"))
			parts := strings.SplitN(kv, "=", 2)
			if len(parts) == 2 {
				detail.Tags = append(detail.Tags, model.Tag{Key: parts[0], Value: parts[1]})
			}
		}
	}
	return detail
}

// parseCfnOutput parses the output of "awsctrl -c cfn ..." into the included
// resources and generator warnings. Expected lines look like:
//
//	Resource: AWS::EC2::Instance InstanceId=i-0123456789abcdef0
//	Status: CREATE_IN_PROGRESS
//	Warning: AWS::EC2::Instance InstanceId=i-xxxx: /Properties/UserData ...
//	Template: /path/to/template.yaml
func parseCfnOutput(output string) (resources, warnings []string) {
	for _, line := range strings.Split(output, "\n") {
		trimmed := strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(trimmed, "Resource:"):
			resources = append(resources, strings.TrimSpace(strings.TrimPrefix(trimmed, "Resource:")))
		case strings.HasPrefix(trimmed, "Warning:"):
			warnings = append(warnings, strings.TrimSpace(strings.TrimPrefix(trimmed, "Warning:")))
		}
	}
	return resources, warnings
}

// parseSGList parses the output of "awsctrl -c sglist ...". Expected lines:
//
//	SG: sg-xxxx (web-sg)
func parseSGList(output string) []model.SGSummary {
	var list []model.SGSummary
	for _, line := range strings.Split(output, "\n") {
		trimmed := strings.TrimSpace(line)
		if !strings.HasPrefix(trimmed, "SG:") {
			continue
		}
		rest := strings.TrimSpace(strings.TrimPrefix(trimmed, "SG:"))
		id := model.SGIDFromDetail(rest)
		name := strings.TrimSpace(strings.TrimPrefix(rest, id))
		name = strings.TrimSuffix(strings.TrimPrefix(name, "("), ")")
		if id != "" {
			list = append(list, model.SGSummary{ID: id, Name: name})
		}
	}
	return list
}

// parseSGCreated returns the group ID from the output of "awsctrl -c sgcreate ...":
//
//	Created: sg-xxxx (web-sg)
func parseSGCreated(output string) string {
	for _, line := range strings.Split(output, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "Created:") {
			return model.SGIDFromDetail(strings.TrimSpace(strings.TrimPrefix(trimmed, "Created:")))
		}
	}
	return ""
}

// parseSGRules parses the output of "awsctrl -c sgrules -g ...". Expected lines:
//
//	Group: sg-xxxx (web-sg)
//	Rule: ingress, tcp, 22, 22, 203.0.113.5/32, office ssh
//	RuleOther: ingress, tcp, 443, 443, sg-yyyy
func parseSGRules(output string) (group string, rules []model.SGRule) {
	for _, line := range strings.Split(output, "\n") {
		trimmed := strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(trimmed, "Group:"):
			group = strings.TrimSpace(strings.TrimPrefix(trimmed, "Group:"))
		case strings.HasPrefix(trimmed, "Rule:"):
			p := strings.SplitN(strings.TrimPrefix(trimmed, "Rule:"), ",", 6)
			if len(p) != 6 {
				continue
			}
			rules = append(rules, model.SGRule{
				Direction: strings.TrimSpace(p[0]), Protocol: strings.TrimSpace(p[1]),
				FromPort: strings.TrimSpace(p[2]), ToPort: strings.TrimSpace(p[3]),
				Cidr: strings.TrimSpace(p[4]), Description: strings.TrimSpace(p[5]),
				Editable: true,
			})
		case strings.HasPrefix(trimmed, "RuleOther:"):
			p := strings.SplitN(strings.TrimPrefix(trimmed, "RuleOther:"), ",", 5)
			if len(p) != 5 {
				continue
			}
			rules = append(rules, model.SGRule{
				Direction: strings.TrimSpace(p[0]), Protocol: strings.TrimSpace(p[1]),
				FromPort: strings.TrimSpace(p[2]), ToPort: strings.TrimSpace(p[3]),
				Cidr: strings.TrimSpace(p[4]),
			})
		}
	}
	return group, rules
}

// parseSubnetOutput parses the output of "awsctrl -c describe -t Subnet"
// (see utils/describe.go). Expected lines look like:
//
//	Subnet: subnet-xxx, vpc-xxx, 10.0.1.0/24, ap-northeast-1a, available, 251, default=false, publicIP=true, Name=web-a
//
// The name is last and may contain commas.
func parseSubnetOutput(output string) []model.Subnet {
	var list []model.Subnet
	for _, line := range strings.Split(output, "\n") {
		trimmed := strings.TrimSpace(line)
		if !strings.HasPrefix(trimmed, "Subnet:") {
			continue
		}
		p := strings.SplitN(strings.TrimPrefix(trimmed, "Subnet:"), ",", 9)
		if len(p) != 9 {
			continue
		}
		for i := range p {
			p[i] = strings.TrimSpace(p[i])
		}
		list = append(list, model.Subnet{
			ID: p[0], VpcID: p[1], Cidr: p[2], AZ: p[3], State: p[4], AvailableIPs: p[5],
			Default:  strings.TrimPrefix(p[6], "default=") == "true",
			PublicIP: strings.TrimPrefix(p[7], "publicIP=") == "true",
			Name:     strings.TrimPrefix(p[8], "Name="),
		})
	}
	return list
}

// parseBatchOutput parses the output of "awsctrl -c describe -t Batch [-n <queue>]"
// (see utils/batch.go). Expected lines look like:
//
//	ComputeEnv: my-ce, MANAGED, ENABLED, VALID, FARGATE, 0/0/2 vCPUs
//	JobQueue: my-queue, ENABLED, VALID, priority 1
//	Job: <id>, <name>, SUCCEEDED, Essential container in task exited
//
// The job status reason is last and may contain commas.
func parseBatchOutput(output string) ([]model.BatchComputeEnv, []model.BatchJobQueue, []model.BatchJob) {
	var envs []model.BatchComputeEnv
	var queues []model.BatchJobQueue
	var jobs []model.BatchJob

	fields := func(line, prefix string, n int) []string {
		parts := strings.SplitN(strings.TrimPrefix(line, prefix), ",", n)
		for i := range parts {
			parts[i] = strings.TrimSpace(parts[i])
		}
		return parts
	}

	for _, line := range strings.Split(output, "\n") {
		trimmed := strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(trimmed, "ComputeEnv:"):
			p := fields(trimmed, "ComputeEnv:", 6)
			if len(p) != 6 {
				continue
			}
			envs = append(envs, model.BatchComputeEnv{Name: p[0], Type: p[1], State: p[2], Status: p[3], ResourceType: p[4], VCPUs: p[5]})
		case strings.HasPrefix(trimmed, "JobQueue:"):
			p := fields(trimmed, "JobQueue:", 4)
			if len(p) != 4 {
				continue
			}
			queues = append(queues, model.BatchJobQueue{Name: p[0], State: p[1], Status: p[2], Priority: strings.TrimPrefix(p[3], "priority ")})
		case strings.HasPrefix(trimmed, "Job:"):
			p := fields(trimmed, "Job:", 4)
			if len(p) < 3 {
				continue
			}
			job := model.BatchJob{ID: p[0], Name: p[1], Status: p[2]}
			if len(p) == 4 {
				job.Reason = p[3]
			}
			jobs = append(jobs, job)
		}
	}
	return envs, queues, jobs
}

// parseS3Buckets parses the output of "awsctrl -c describe -t S3"
// (see utils/s3.go). Expected lines look like:
//
//	Bucket: 2024-05-01T09:00:00Z, my-bucket
func parseS3Buckets(output string) []model.S3Bucket {
	var list []model.S3Bucket
	for _, line := range strings.Split(output, "\n") {
		trimmed := strings.TrimSpace(line)
		if !strings.HasPrefix(trimmed, "Bucket:") {
			continue
		}
		p := strings.SplitN(strings.TrimPrefix(trimmed, "Bucket:"), ",", 2)
		if len(p) != 2 {
			continue
		}
		list = append(list, model.S3Bucket{Created: strings.TrimSpace(p[0]), Name: strings.TrimSpace(p[1])})
	}
	return list
}

// parseS3Objects parses the output of "awsctrl -c describe -t S3 -b <bucket>"
// (see utils/s3.go). Expected lines look like:
//
//	Object: 10240, 2026-11-20T08:15:00Z, STANDARD, uploads/a b, c.mp3
//	Truncated: true
//
// The key is last and is kept as-is (it may contain commas and spaces).
func parseS3Objects(output string) (objs []model.S3Object, truncated bool) {
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimRight(line, "\r")
		if strings.HasPrefix(line, "Truncated: true") {
			truncated = true
			continue
		}
		if !strings.HasPrefix(line, "Object: ") {
			continue
		}
		p := strings.SplitN(strings.TrimPrefix(line, "Object: "), ", ", 4)
		if len(p) != 4 {
			continue
		}
		size, _ := strconv.ParseInt(p[0], 10, 64)
		objs = append(objs, model.S3Object{Size: size, LastModified: p[1], StorageClass: p[2], Key: p[3]})
	}
	return objs, truncated
}
