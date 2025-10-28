package commands

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/matiaet98/arcctl/internal/kube"
	"github.com/matiaet98/arcctl/internal/portforwards"

	"github.com/spf13/cobra"
)

const (
	Red        = "\033[31m"
	Green      = "\033[32m"
	Yellow     = "\033[33m"
	Blue       = "\033[34m"
	ResetColor = "\033[0m"
)

type PortForwardCmd struct {
	Path string
	Cmd  *cobra.Command
}

func (pf *PortForwardCmd) Init() {
	pf.Cmd = &cobra.Command{
		Use:   "portforward",
		Short: "Portforward",
		Long:  `Portforward`,
		Run:   pf.Run,
	}
	pf.Cmd.Flags().StringVarP(&pf.Path, "path", "p", "./config.json", "path to the config file")
}

func (pf *PortForwardCmd) Run(cmd *cobra.Command, args []string) {
	cfg := portforwards.New()
	err := cfg.ReadFromFile(pf.Path)
	if err != nil {
		log.Fatal(`error while reading from file. err: `, err)
	}
	kubeconfig := os.Getenv("KUBECONFIG")
	if kubeconfig == "" {
		fmt.Println("warning: trying to load default kubeconfig from ~/.kube/config - you should set your KUBECONFIG environment variable")
		kubeconfig = os.Getenv("HOME") + "/.kube/config"
	}
	k, err := kube.NewK8s(kubeconfig, cfg.GetContexts())
	if err != nil {
		log.Fatal(`error creating kube clients. err: `, err)
	}
	defer k.StopPortForwards()
	log.Printf("%sStarting portforwards%s\n", Green, ResetColor)
	for _, c := range *cfg {
		go func() {
			for _, port := range c.Ports {
				err := k.StartPortForward(cmd.Context(), c.KubeContext, c.Namespace, c.GetLabelSelector(), port.Local, port.Pod)
				if err != nil {
					log.Println(`cant get pods. err: `, err)
				}
				if c.Alias != "" {
					log.Printf("%sPort forwarding for service with Alias: %s Port: %s %s\n", Green, c.Alias, port.Local, ResetColor)
				}
			}
		}()
	}
	done := make(chan os.Signal, 1)
	signal.Notify(done, syscall.SIGINT, syscall.SIGTERM)
	<-done
}

func (pf *PortForwardCmd) GetCmd() *cobra.Command {
	return pf.Cmd
}
