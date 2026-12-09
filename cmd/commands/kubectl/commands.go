package kubectl

import (
	"fmt"
	"os/exec"
	"strings"

	"github.com/gdamore/tcell/v2"

	"github.com/rivo/tview"
	"github.com/spf13/cobra"
	"github.com/v3-nu/vvv/cmd/utils"
	"github.com/v3-nu/vvv/internal/types"
)

func KubectlListContexts(cmd *cobra.Command) {
	cmd.AddCommand(
		&cobra.Command{
			Use:     "getcontexts",
			Aliases: []string{"getctx", "getc"},
			Short:   "List kubeconfig contexts",
			Run:     utils.AliasCommand("kubectl config get-contexts"),
		},
	)
}

func KubectlSetContext(cmd *cobra.Command) {
	cmd.AddCommand(
		&cobra.Command{
			Use:     "usecontext [context]",
			Aliases: []string{"setc", "con", "usectx", "usec"},
			Short:   "Set the current-context in the kubeconfig",
			Args:    cobra.ExactArgs(1),
			ValidArgsFunction: firstArgOnly(func() ([]string, cobra.ShellCompDirective) {
				return completeKubectl("config", "get-contexts", "-o", "name")
			}),
			Run: utils.AliasCommand("kubectl config use-context %s"),
		},
	)
}

func KubectlSetNamespace(cmd *cobra.Command) {
	cmd.AddCommand(
		&cobra.Command{
			Use:     "setns [namespace]",
			Aliases: []string{"setn"},
			Short:   "Set the current namespace in the kubeconfig",
			Args:    cobra.ExactArgs(1),
			ValidArgsFunction: firstArgOnly(func() ([]string, cobra.ShellCompDirective) {
				return completeKubectl("get", "namespaces", "-o", "jsonpath={.items[*].metadata.name}")
			}),
			Run: utils.AliasCommand("kubectl config set-context --current --namespace %s"),
		},
	)
}

func KubectlRemoveFinalizers(cmd *cobra.Command) {
	cmd.AddCommand(
		&cobra.Command{
			Use:       "patchfinalizers [namespace] [resource]",
			Aliases:   []string{"patchfin", "delfin"},
			Short:     "Remove finalizers from a resource",
			Args:      cobra.ExactArgs(2),
			ValidArgs: []string{"namespace", "resource"},
			Run:       utils.AliasCommandArgpos("kubectl -n %s get %s -o json | jq 'del(.finalizers[])' | kubectl -n %s replace --raw %s -f -", 0, 1, 0, 1),
		},
	)
}

func KubectlGetDecodedSecret(cmd *cobra.Command) {
	cmd.AddCommand(
		&cobra.Command{
			Use:     "getsecret [namespace] [secret]",
			Aliases: []string{"getsec", "gsec"},
			Short:   "Get a secret and decode it",
			Args:    cobra.MaximumNArgs(2),
			// 1st arg: secret in current namespace; 2nd arg: secret in the namespace given as 1st arg
			ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
				kargs := []string{"get", "secrets", "-o", "jsonpath={.items[*].metadata.name}"}
				switch len(args) {
				case 0:
				case 1:
					kargs = append(kargs, "-n", args[0])
				default:
					return nil, cobra.ShellCompDirectiveNoFileComp
				}
				return completeKubectl(kargs...)
			},
			Run: func(cmd *cobra.Command, args []string) {
				if len(args) == 2 {
					utils.RunBash("kubectl get secret -n %s %s -o go-template='{{range $k,$v := .data}}{{printf \"%%s: \" $k}}{{if not $v}}{{$v}}{{else}}{{$v | base64decode}}{{end}}{{\"\\n\"}}{{end}}'", args[0], args[1])
				}
				if len(args) == 1 {
					utils.RunBash("kubectl get secret %s -o go-template='{{range $k,$v := .data}}{{printf \"%%s: \" $k}}{{if not $v}}{{$v}}{{else}}{{$v | base64decode}}{{end}}{{\"\\n\"}}{{end}}'", args[0])
				}
			},
		},
	)
}

func KubectlChooseNamespace(cmd *cobra.Command) {
	cmdx := &cobra.Command{
		Use:     "namespace",
		Aliases: []string{"ns", "n"},
		Short:   "Choose a kubeconfig namespace",
		Run: func(cmd *cobra.Command, args []string) {
			namespaces, err := utils.RunBashReturn("kubectl get namespaces -o name")
			if err != nil {
				fmt.Println("Error getting namespaces:", err)
				return
			}

			var items [][2]string
			for _, ns := range strings.Split(string(namespaces), "\n") {
				if ns = strings.TrimPrefix(ns, "namespace/"); ns != "" {
					items = append(items, [2]string{ns, ""})
				}
			}

			if choice := choose("namespace", items); choice != "" {
				utils.RunBash("kubectl config set-context --current --namespace %s", choice)
			}
		},
	}

	cmd.AddCommand(cmdx)
}

func KubectlChooseContext(cmd *cobra.Command) {
	cmdx := &cobra.Command{
		Use:     "context",
		Aliases: []string{"ctx", "c"},
		Short:   "Choose a kubeconfig context",
		Run: func(cmd *cobra.Command, args []string) {
			kubeconfig, err := types.TryGetKubeConfig()
			if err != nil {
				fmt.Println("Error reading kubeconfig:", err)
				return
			}

			var items [][2]string
			for _, cx := range kubeconfig.Contexts {
				ctxDesc := cx.Context.Namespace
				if cl, ok := kubeconfig.ClustersMap[cx.Context.Cluster]; ok {
					ctxDesc = fmt.Sprintf("%s (ns: %s)", cl.Cluster.Server, cx.Context.Namespace)
				}
				items = append(items, [2]string{cx.Name, ctxDesc})
			}

			if choice := choose("context", items); choice != "" {
				utils.RunBash("kubectl config use-context %s", choice)
			}
		},
	}

	cmd.AddCommand(cmdx)
}

// choose shows a list of {name, description} items with a filter input on top.
// Typing filters the list, arrows move, Enter selects, Esc quits. Returns "" if nothing was chosen.
func choose(what string, items [][2]string) string {
	app := tview.NewApplication()
	list := tview.NewList()
	input := tview.NewInputField().SetLabel("Filter " + what + " (Esc to quit): ")
	choice := ""

	fill := func(filter string) {
		list.Clear()
		filter = strings.ToLower(filter)
		for _, it := range items {
			if strings.Contains(strings.ToLower(it[0]), filter) || strings.Contains(strings.ToLower(it[1]), filter) {
				list.AddItem(it[0], it[1], 0, nil)
			}
		}
	}
	fill("")

	list.SetSelectedFunc(func(_ int, main, _ string, _ rune) {
		choice = main
		app.Stop()
	})
	input.SetChangedFunc(fill)
	input.SetInputCapture(func(ev *tcell.EventKey) *tcell.EventKey {
		switch ev.Key() {
		case tcell.KeyUp, tcell.KeyDown, tcell.KeyPgUp, tcell.KeyPgDn:
			list.InputHandler()(ev, func(tview.Primitive) {})
			return nil
		case tcell.KeyEnter:
			if list.GetItemCount() > 0 {
				choice, _ = list.GetItemText(list.GetCurrentItem())
				app.Stop()
			}
			return nil
		case tcell.KeyEsc:
			app.Stop()
			return nil
		}
		return ev
	})

	flex := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(input, 1, 0, true).
		AddItem(list, 0, 1, false)

	if err := app.SetRoot(flex, true).SetFocus(input).EnableMouse(true).Run(); err != nil {
		fmt.Println("Error running chooser:", err)
		return ""
	}

	return choice
}

// completeKubectl runs kubectl with the given args and returns the whitespace-separated output as completions.
func completeKubectl(kargs ...string) ([]string, cobra.ShellCompDirective) {
	out, err := exec.Command("kubectl", kargs...).Output()
	if err != nil {
		return nil, cobra.ShellCompDirectiveError
	}
	return strings.Fields(string(out)), cobra.ShellCompDirectiveNoFileComp
}

func firstArgOnly(f func() ([]string, cobra.ShellCompDirective)) cobra.CompletionFunc {
	return func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		if len(args) > 0 {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		return f()
	}
}
