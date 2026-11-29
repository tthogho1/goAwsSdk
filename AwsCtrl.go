package main

import (
	"awsctrl/types"
	"awsctrl/utils"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/apprunner"
	"github.com/aws/aws-sdk-go/service/batch"
	"github.com/aws/aws-sdk-go/service/cloudformation"
	"github.com/aws/aws-sdk-go/service/costexplorer"
	"github.com/aws/aws-sdk-go/service/ec2"
	"github.com/aws/aws-sdk-go/service/ecs"
	"github.com/aws/aws-sdk-go/service/iam"
	"github.com/aws/aws-sdk-go/service/s3"
)

func Usage() {
	fmt.Println()

	fmt.Println("Usage: goAwsSdk [options]")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("awsctrl -c describe -t EC2 -i <instanceid> <-p> <pattern>")
	fmt.Println("awsctrl -c describe -t AMI ")
	fmt.Println("awsctrl -c describe -t SecurityGroup ")
	fmt.Println("awsctrl -c describe -t IAM [-p <role name regexp>]")
	fmt.Println("awsctrl -c describe -t Subnet [-vpc <vpc id>]")
	fmt.Println("awsctrl -c appRunner -t EC2 -i <instanceid>")
	fmt.Println("awsctrl -c up -t EC2 -i <instanceid>")
	fmt.Println("awsctrl -c up -t appRunner -s <service arn>")
	fmt.Println("awsctrl -c describe -t S3  (list buckets)")
	fmt.Println("awsctrl -c describe -t S3 -b <bucketName> [-prefix <key prefix>] [-max <n>]  (list objects)")
	fmt.Println("awsctrl -c S3download -b <bucketName> -t <localdir>")
	fmt.Println("awsctrl -c S3upload -b <bucketName> -f <localfile>")
	fmt.Println("awsctrl -c S3upload -b <bucketName> -t <localdir>")
	fmt.Println("awsctrl -c describe -t ECS               (list clusters)")
	fmt.Println("awsctrl -c describe -t ECS -n <cluster>  (list task ARNs in a cluster)")
	fmt.Println("awsctrl -c describe -t Batch [-n <job queue>]")
	fmt.Println("awsctrl -c up|down -t Batch -n <compute environment>")
	fmt.Println("awsctrl -c submit -t Batch -n <job queue> -jobdef <job definition[:revision]> [-jobname <name>]")
	fmt.Println("awsctrl -c cost -start <YYYY-MM-DD> -end <YYYY-MM-DD>")
	fmt.Println("awsctrl -c detail -t EC2 -i <instanceid>")
	fmt.Println("awsctrl -c detail -t IAM -n <role name> [-o <file.json>]")
	fmt.Println("awsctrl -c create -t EC2 -ami <ami id> -type <instance type> -key <string> -nerwork-interfaces <string>")
	fmt.Println("awsctrl -c exec -exec <cmdstring> -t EC2 -i <instanceid> ")
	fmt.Println("awsctrl -c cfn -t EC2 -i <instanceid>,<instanceid> -o <template.yaml> [-related=false]")
	fmt.Println("awsctrl -c vpclist")
	fmt.Println("awsctrl -c sglist -vpc <vpc id>")
	fmt.Println("awsctrl -c sgrules -g <group id>")
	fmt.Println("awsctrl -c sgadd -g <group id> -dir ingress|egress -proto tcp|udp|icmp|-1 -from <port> -to <port> -cidr <cidr> [-desc <text>]")
	fmt.Println("awsctrl -c sgdel -g <group id> -dir ingress|egress -proto tcp|udp|icmp|-1 -from <port> -to <port> -cidr <cidr>")
	fmt.Println("awsctrl -c sgcreate -vpc <vpc id> -n <group name> [-desc <text>]")
	fmt.Println("awsctrl -c sgdelete -g <group id>")
	fmt.Println("awsctrl -c setsg -t EC2 -i <instanceid> -g <group id>,<group id>")

	fmt.Println()
	fmt.Println("options detail:")
	flag.PrintDefaults()
}

type Options struct {
	profile       *string
	region        *string
	cmd           *string
	target        *string
	help          *string
	serviceArn    *string
	instansString *string
	bucketName    *string
	prefix        *string
	max           *int64
	pattern       *string
	name          *string
	file          *string
	start         *string
	end           *string
	ec2type       *string
	amiString     *string
	keyPair       *string
	groupID       *string
	cmdstring     *string
	output        *string
	related       *bool
	sgDir         *string
	sgProto       *string
	sgFrom        *int64
	sgTo          *int64
	sgCidr        *string
	sgDesc        *string
	vpcID         *string
	jobDef        *string
	jobName       *string
	network       *types.NetWorkIF
}

func OptionParse() Options {

	Options := Options{}
	Options.profile = flag.String("profile", "default", "Specifiy Credential profile")
	Options.region = flag.String("region", "ap-northeast-1", "Specify AWS region")
	Options.cmd = flag.String("c", "describe", "command : describe | up |down | S3download | AMI |exec | cfn | submit")
	Options.target = flag.String("t", "EC2", "target : EC2 | appRunner | local dir | ECS | Batch | SecurityGroup | IAM | Subnet | S3")
	Options.pattern = flag.String("p", "", "regression pattern for Names of Tag")
	Options.file = flag.String("f", "", "upload file name")
	Options.name = flag.String("n", "", "cluster name / Batch: job queue or compute environment / sgcreate: group name / detail -t IAM: role name")
	Options.help = flag.String("h", "", "help")

	Options.start = flag.String("start", "", "start time YYYY-MM-DD")
	Options.end = flag.String("end", "", "end time YYYY-MM-DD")

	Options.serviceArn = flag.String("s", "", "service arn")
	Options.instansString = flag.String("i", "", "instance id")
	Options.bucketName = flag.String("b", "", "bucket name")
	Options.max = flag.Int64("max", 0, "describe -t S3 -b: list at most this many objects (0 = all)")
	Options.prefix = flag.String("prefix", "", "describe -t S3: only list keys starting with this prefix")

	Options.ec2type = flag.String("ec2type", "t2.micro", "instance type")
	Options.keyPair = flag.String("key", "", "key pair name")
	Options.amiString = flag.String("ami", "", "ami id")
	Options.groupID = flag.String("g", "", "group id")

	Options.cmdstring = flag.String("exec", "", "command string")

	Options.output = flag.String("o", "template.yaml", "output file for cfn / detail -t IAM: JSON file (default: stdout)")
	Options.related = flag.Bool("related", true, "cfn: also include VPC, Subnet and Security Groups of the instances")

	Options.sgDir = flag.String("dir", "ingress", "sgadd/sgdel: rule direction ingress | egress")
	Options.sgProto = flag.String("proto", "tcp", "sgadd/sgdel: protocol tcp | udp | icmp | -1 (all)")
	Options.sgFrom = flag.Int64("from", -1, "sgadd/sgdel: from port (ICMP type)")
	Options.sgTo = flag.Int64("to", -1, "sgadd/sgdel: to port (ICMP code)")
	Options.sgCidr = flag.String("cidr", "", "sgadd/sgdel: IPv4 CIDR, e.g. 203.0.113.5/32")
	Options.sgDesc = flag.String("desc", "", "sgadd: rule description / sgcreate: group description")
	Options.vpcID = flag.String("vpc", "", "sglist / sgcreate / describe -t Subnet: VPC id")

	Options.jobDef = flag.String("jobdef", "", "submit: Batch job definition name[:revision]")
	Options.jobName = flag.String("jobname", "", "submit: Batch job name (default: <jobdef>-<timestamp>)")

	// json部分
	netWorkFlag := &types.NetWorkIF{Data: make(map[string]interface{})}
	flag.Var(netWorkFlag, "network-interfaces", "JSON形式の入力")
	flag.Parse()

	Options.network = netWorkFlag

	//
	fmt.Printf("Parsed JSON: %+v\n", netWorkFlag.Data)

	return Options
}

func main() {

	Options := OptionParse()

	fmt.Printf("profile: %s, region: %s\n", *Options.profile, *Options.region)

	instanceIds := strings.Split(*Options.instansString, ",")
	sess := session.Must(session.NewSessionWithOptions(session.Options{
		Profile: *Options.profile, // specify profile
	}))

	if *Options.help == "help" {
		flag.PrintDefaults()
		Usage()
		return
	}

	switch *Options.cmd {
	case "exec":
		execSession, err := session.NewSessionWithOptions(session.Options{
			Config: aws.Config{
				Region: aws.String(*Options.region),
			},
			Profile: *Options.profile})

		if err != nil {
			fmt.Println("failed to create session", err)
			return
		}
		utils.Exec(execSession, *Options.instansString, *Options.cmdstring)
	case "create":
		if *Options.target == "EC2" {
			svc := ec2.New(sess, aws.NewConfig().WithRegion(*Options.region))
			utils.CreateInstance(svc, *Options.amiString, *Options.ec2type, *Options.keyPair, *Options.network)
		} else {
			fmt.Println("create target " + *Options.target + " is Invalid")
		}
	case "cfn":
		if *Options.target != "EC2" {
			fmt.Println("cfn target " + *Options.target + " is Invalid")
			os.Exit(1)
		}
		ec2Svc := ec2.New(sess, aws.NewConfig().WithRegion(*Options.region))
		cfnSvc := cloudformation.New(sess, aws.NewConfig().WithRegion(*Options.region))
		if err := utils.GenerateCfnTemplate(ec2Svc, cfnSvc, instanceIds, *Options.related, *Options.output); err != nil {
			fmt.Println("Error: " + err.Error())
			os.Exit(1)
		}
	case "vpclist":
		svc := ec2.New(sess, aws.NewConfig().WithRegion(*Options.region))
		if err := utils.ListVPCs(svc); err != nil {
			fmt.Println("Error: " + err.Error())
			os.Exit(1)
		}
	case "sglist", "sgrules", "sgadd", "sgdel", "sgcreate", "sgdelete", "setsg":
		svc := ec2.New(sess, aws.NewConfig().WithRegion(*Options.region))
		rule := utils.SGRuleSpec{
			GroupID:     *Options.groupID,
			Direction:   *Options.sgDir,
			Protocol:    *Options.sgProto,
			FromPort:    *Options.sgFrom,
			ToPort:      *Options.sgTo,
			Cidr:        *Options.sgCidr,
			Description: *Options.sgDesc,
		}
		var err error
		switch *Options.cmd {
		case "sglist":
			err = utils.ListSecurityGroups(svc, *Options.vpcID)
		case "sgrules":
			err = utils.DescribeSecurityGroupRules(svc, *Options.groupID)
		case "sgadd":
			err = utils.AddSecurityGroupRule(svc, rule)
		case "sgdel":
			err = utils.DeleteSecurityGroupRule(svc, rule)
		case "sgcreate":
			err = utils.CreateSecurityGroup(svc, *Options.vpcID, *Options.name, *Options.sgDesc)
		case "sgdelete":
			err = utils.DeleteSecurityGroup(svc, *Options.groupID)
		case "setsg":
			err = utils.SetInstanceSecurityGroups(svc, *Options.instansString, strings.Split(*Options.groupID, ","))
		}
		if err != nil {
			fmt.Println("Error: " + err.Error())
			os.Exit(1)
		}
	case "submit":
		if *Options.target != "Batch" {
			fmt.Println("submit target " + *Options.target + " is Invalid")
			os.Exit(1)
		}
		svc := batch.New(sess, aws.NewConfig().WithRegion(*Options.region))
		if err := utils.SubmitBatchJob(svc, *Options.name, *Options.jobDef, *Options.jobName); err != nil {
			fmt.Println("Error: " + err.Error())
			os.Exit(1)
		}
	case "cost":
		svc := costexplorer.New(sess)
		utils.Cost(svc, *Options.start, *Options.end)
	case "detail":
		if *Options.target == "EC2" {
			svc := ec2.New(sess, aws.NewConfig().WithRegion(*Options.region))
			utils.DescribeInstanceDetail(svc, Options.instansString)
		} else if *Options.target == "IAM" {
			if err := describeIAMRole(sess, *Options.name, *Options.output, flagWasSet("o")); err != nil {
				fmt.Println("Error: " + err.Error())
				os.Exit(1)
			}
		} else {
			fmt.Println("detail target " + *Options.target + " is Invalid")
		}
	case "describe":
		//  create a EC2 service client
		if *Options.target == "EC2" {
			svc := ec2.New(sess, aws.NewConfig().WithRegion(*Options.region))
			utils.Describe(svc, Options.pattern)

		} else if *Options.target == "appRunner" {
			svc := apprunner.New(sess, aws.NewConfig().WithRegion(*Options.region))
			utils.DescribeAppRunner(svc, Options.pattern)

		} else if *Options.target == "ECS" {
			svc := ecs.New(sess, aws.NewConfig().WithRegion(*Options.region))
			if *Options.name == "" {
				if err := utils.ListECSClusters(svc); err != nil {
					fmt.Println("Error: " + err.Error())
					os.Exit(1)
				}
			} else {
				utils.DescribeECS(svc, Options.name)
			}

		} else if *Options.target == "Batch" {
			svc := batch.New(sess, aws.NewConfig().WithRegion(*Options.region))
			if err := utils.DescribeBatch(svc, *Options.name); err != nil {
				fmt.Println("Error: " + err.Error())
				os.Exit(1)
			}

		} else if *Options.target == "AMI" {
			svc := ec2.New(sess, aws.NewConfig().WithRegion(*Options.region))
			utils.DescribeAMI(svc, Options.pattern)

		} else if *Options.target == "SecurityGroup" {
			svc := ec2.New(sess, aws.NewConfig().WithRegion(*Options.region))
			utils.DescribeSecurityGroup(svc, Options.groupID)

		} else if strings.EqualFold(*Options.target, "Subnet") {
			svc := ec2.New(sess, aws.NewConfig().WithRegion(*Options.region))
			if err := utils.DescribeSubnets(svc, *Options.vpcID); err != nil {
				fmt.Println("Error: " + err.Error())
				os.Exit(1)
			}

		} else if *Options.target == "S3" {
			var err error
			if *Options.bucketName == "" {
				err = utils.ListBuckets(s3.New(sess, aws.NewConfig().WithRegion(*Options.region)))
			} else {
				err = utils.ListObjects(sess, *Options.region, *Options.bucketName, *Options.prefix, *Options.max)
			}
			if err != nil {
				fmt.Println("Error: " + err.Error())
				os.Exit(1)
			}

		} else if *Options.target == "IAM" {
			svc := iam.New(sess)
			if err := utils.ListIAMRoles(svc, *Options.pattern); err != nil {
				fmt.Println("Error: " + err.Error())
				os.Exit(1)
			}

		} else {
			fmt.Println("describe target " + *Options.target + " is Invalid")
		}
	case "up":
		if *Options.target == "EC2" {
			svc := ec2.New(sess, aws.NewConfig().WithRegion(*Options.region))
			utils.Up(svc, instanceIds)
		} else if *Options.target == "appRunner" {
			svc := apprunner.New(sess, aws.NewConfig().WithRegion(*Options.region))
			utils.UpAppRunner(svc, Options.serviceArn)
		} else if *Options.target == "Batch" {
			svc := batch.New(sess, aws.NewConfig().WithRegion(*Options.region))
			if err := utils.SetBatchComputeEnvironmentState(svc, *Options.name, true); err != nil {
				fmt.Println("Error: " + err.Error())
				os.Exit(1)
			}
		}
	case "down":
		if *Options.target == "EC2" {
			svc := ec2.New(sess, aws.NewConfig().WithRegion(*Options.region))
			utils.Down(svc, instanceIds)
		} else if *Options.target == "appRunner" {
			svc := apprunner.New(sess, aws.NewConfig().WithRegion(*Options.region))
			utils.DownAppRunner(svc, Options.serviceArn)
		} else if *Options.target == "Batch" {
			svc := batch.New(sess, aws.NewConfig().WithRegion(*Options.region))
			if err := utils.SetBatchComputeEnvironmentState(svc, *Options.name, false); err != nil {
				fmt.Println("Error: " + err.Error())
				os.Exit(1)
			}
		} else if *Options.target == "ECS" {
			svc := ecs.New(sess, aws.NewConfig().WithRegion(*Options.region))
			utils.DownECS(svc, Options.name)
		}
	case "S3download":
		sess, errs3 := session.NewSession(&aws.Config{
			Region: aws.String(*Options.region),
		})
		if errs3 != nil {
			fmt.Println(errs3)
		}

		svc := s3.New(sess)
		utils.Download(svc, *Options.bucketName, *Options.target)
	case "S3upload":
		sess, errs3 := session.NewSessionWithOptions(session.Options{
			Config: aws.Config{
				Region: aws.String(*Options.region),
			},
			Profile: *Options.profile,
		})

		if errs3 != nil {
			fmt.Println(errs3)
		}

		svc := s3.New(sess)
		if *Options.file != "" {
			utils.UploadFile(svc, *Options.bucketName, *Options.file)
		} else {
			utils.Upload(svc, *Options.bucketName, *Options.target)
		}

	default:
		Usage()
	}
}

// describeIAMRole prints the role's JSON to stdout, or writes it to output
// when -o was given explicitly (its default is the cfn template name).
func describeIAMRole(sess *session.Session, roleName, output string, toFile bool) error {
	svc := iam.New(sess)
	if !toFile {
		return utils.DescribeIAMRole(svc, roleName, os.Stdout)
	}
	f, err := os.Create(output)
	if err != nil {
		return err
	}
	if err := utils.DescribeIAMRole(svc, roleName, f); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	fmt.Println("Written: " + output)
	return nil
}

// flagWasSet reports whether the named flag was given on the command line.
func flagWasSet(name string) bool {
	set := false
	flag.Visit(func(f *flag.Flag) {
		if f.Name == name {
			set = true
		}
	})
	return set
}
