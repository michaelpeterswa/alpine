package wallet

import (
	"fmt"
	"log"
	"os"
	"regexp"

	"github.com/gdamore/tcell/v2"
	"github.com/michaelpeterswa/alpine/internal/server/blockchain"
	"github.com/rivo/tview"
	"github.com/spf13/cobra"
)

type PageWrapper struct {
	Pages *tview.Pages
}

var (
	currentWallet *Wallet
	serverURL     string
)

func Run(cmd *cobra.Command) {

	app := tview.NewApplication()

	pages := tview.NewPages()

	pwrap := PageWrapper{
		Pages: pages,
	}

	dirFlag, err := cmd.Flags().GetString("directory")
	if err != nil {
		log.Fatal("couldn't gather flags")
	}

	serverURL, err = cmd.Flags().GetString("server")
	if err != nil {
		log.Fatal("couldn't get server flag")
	}

	menuFlex := buildMenuPage(app, pwrap)
	createFlex := buildWalletCreationPage(app, pwrap)
	noWalletFlex := buildNoWalletPage(app, pwrap)
	loaderFlex := buildLoaderPage(app, pwrap, dirFlag)

	pages.AddPage("menu", menuFlex, true, true)
	pages.AddPage("create", createFlex, true, false)
	pages.AddPage("nowallet", noWalletFlex, true, false)
	pages.AddPage("loader", loaderFlex, true, false)

	if err := app.SetRoot(pages, true).Run(); err != nil {
		panic(err)
	}
}

func (pw PageWrapper) Switch(s string) {
	pw.Pages.SwitchToPage(s)
}

func buildMenuPage(app *tview.Application, pwrap PageWrapper) *tview.Flex {
	menuList := tview.NewList().
		AddItem("Create New Alpenglow Wallet", "Generate Keys and Save Wallet to Disk", 'c', func() { pwrap.Switch("create") }).
		AddItem("Open Current Wallet", "Open Wallet that is Currently In Use", 'o', func() {
			if currentWallet != nil {
				pwrap.Switch("account")
			} else {
				pwrap.Switch("nowallet")
			}
		}).
		AddItem("Load Wallet", "Load Wallet from File", 'l', func() { pwrap.Switch("loader") }).
		AddItem("Quit", "Press to exit", 'q', func() {
			app.Stop()
		})

	menuList.SetBorder(true).SetTitle(" Alpenglow Wallet ").SetBackgroundColor(tcell.ColorDefault)

	menuFlex := tview.NewFlex().
		AddItem(menuList, 0, 1, true)

	return menuFlex
}

func buildWalletCreationPage(app *tview.Application, pwrap PageWrapper) *tview.Flex {
	createList := tview.NewList().
		AddItem("Confirm Wallet Creation", "This will generate a new ED25519 Key Pair", 'c', func() { keyPairInitialization(app, pwrap) }).
		AddItem("Back", "Return to Menu", 'b', func() { pwrap.Switch("menu") })

	createList.SetBorder(true).SetTitle(" Create Wallet ").SetBackgroundColor(tcell.ColorDefault)

	createFlex := tview.NewFlex().
		AddItem(createList, 0, 1, true)

	return createFlex
}

func buildAccountPage(app *tview.Application, pwrap PageWrapper, wallet *Wallet) *tview.Flex {
	text := tview.NewTextView()
	text.SetBorder(true).SetTitle(" Account View ").SetBackgroundColor(tcell.ColorDefault)
	text.SetTextAlign(tview.AlignCenter)
	text.SetText(fmt.Sprintf("Account Name: %s\nPublic Key: 0x%x", wallet.Name, *wallet.PublicKey))

	accountList := tview.NewList().
		AddItem("New Transaction", "Create a New Transaction on Alpine", 'n', func() {
			transactionPage := buildTransactionPage(app, pwrap, wallet)
			pwrap.Pages.AddAndSwitchToPage("transaction", transactionPage, true)
		}).
		AddItem("Mine Blocks", "Start mining blocks for Alpine", 'm', func() {
			miningPage := buildMiningPage(app, pwrap, wallet)
			pwrap.Pages.AddAndSwitchToPage("mining", miningPage, true)
		}).
		AddItem("Save Wallet", "Save Alpenglow Wallet", 's', func() {
			err := SaveWallet(*wallet)
			if err != nil {
				log.Println("failed to save wallet")
			}
		}).
		AddItem("Back", "Return to Menu", 'b', func() { pwrap.Switch("menu") })

	accountList.SetBorder(true).SetTitle(" Account Menu ").SetBackgroundColor(tcell.ColorDefault)

	accountFlex := tview.NewFlex().
		AddItem(text, 0, 3, false).
		AddItem(accountList, 0, 1, true)

	accountFlex.InputHandler()

	return accountFlex
}

func buildNoWalletPage(app *tview.Application, pwrap PageWrapper) *tview.Pages {
	noWalletModal := tview.NewModal().
		SetText("No Wallet Currently in Use").
		AddButtons([]string{"Return to Menu", "Quit"}).
		SetDoneFunc(func(buttonIndex int, buttonLabel string) {
			if buttonLabel == "Quit" {
				app.Stop()
			} else if buttonLabel == "Return to Menu" {
				pwrap.Switch("menu")
			}
		})

	noWalletModal.SetBorder(true).SetTitle(" No Wallet ").SetBackgroundColor(tcell.ColorDefault)

	background := tview.NewBox().
		SetBackgroundColor(tcell.ColorDefault)

	pages := tview.NewPages().
		AddPage("background", background, true, true).
		AddPage("modal", noWalletModal, true, true)

	return pages

}

func buildWalletNameInput(app *tview.Application, pwrap PageWrapper) *tview.Form {
	inp := tview.NewForm()

	inp.AddInputField("Enter Wallet Name", "default", 0, nil, nil).
		AddButton("Submit", func() {
			field := inp.GetFormItemByLabel("Enter Wallet Name").(*tview.InputField)
			val := field.GetText()

			currentWallet = CreateNewWallet(val)
			pwrap.Pages.AddAndSwitchToPage("account", buildAccountPage(app, pwrap, currentWallet), true)
		})

	inp.SetBorder(true).SetTitle(" Set Name ").SetBackgroundColor(tcell.ColorDefault)

	return inp
}

func buildLoaderPage(app *tview.Application, pwrap PageWrapper, dir string) *tview.Flex {
	letters := []rune("abcdefghijklmnopqrstuvwxyz")

	loaderList := tview.NewList()

	files, err := os.ReadDir(dir)
	if err != nil {
		log.Printf("couldn't read dir: %s", dir)
	}

	for i, file := range files {
		filename := file.Name()
		fullPath := fmt.Sprintf("%s/%s", dir, filename)
		re := regexp.MustCompile(`\w+.alp.json$`)

		if re.MatchString(filename) {
			if i < len(letters) {
				loaderList.AddItem(filename, fullPath, letters[i], func() {
					LoadWallet(fullPath)
					pwrap.Pages.AddAndSwitchToPage("account", buildAccountPage(app, pwrap, currentWallet), true)
				})
			} else {
				loaderList.AddItem(filename, fullPath, 0, func() {
					LoadWallet(fullPath)
					pwrap.Pages.AddAndSwitchToPage("account", buildAccountPage(app, pwrap, currentWallet), true)
				})
			}
		}
	}

	loaderList.AddItem("Back", "Return to Menu", '0', func() { pwrap.Switch("menu") })
	loaderList.SetBorder(true).SetTitle(" Load Alpenglow Wallet ").SetBackgroundColor(tcell.ColorDefault)

	menuFlex := tview.NewFlex().
		AddItem(loaderList, 0, 1, true)

	return menuFlex
}

func keyPairInitialization(app *tview.Application, pwrap PageWrapper) {
	namePage := buildWalletNameInput(app, pwrap)
	pwrap.Pages.AddAndSwitchToPage("walletname", namePage, true)
}

func buildTransactionPage(app *tview.Application, pwrap PageWrapper, wallet *Wallet) *tview.Form {
	form := tview.NewForm()

	var receiver, amount string

	form.AddInputField("Receiver Address", "", 0, nil, func(text string) {
		receiver = text
	})
	form.AddInputField("Amount", "", 0, nil, func(text string) {
		amount = text
	})
	form.AddButton("Send Transaction", func() {
		// Parse amount
		var amountFloat float64
		_, err := fmt.Sscanf(amount, "%f", &amountFloat)
		if err != nil {
			showError(app, pwrap, "Invalid amount format")
			return
		}

		// Create transaction
		tx := blockchain.NewTransaction(wallet.PublicHex, receiver, amountFloat)

		// Sign transaction
		signedTx, err := wallet.SignTransaction(tx)
		if err != nil {
			showError(app, pwrap, fmt.Sprintf("Failed to sign: %v", err))
			return
		}

		// Submit transaction
		err = wallet.SubmitTransaction(serverURL, signedTx)
		if err != nil {
			showError(app, pwrap, fmt.Sprintf("Failed to submit: %v", err))
			return
		}

		showSuccess(app, pwrap, "Transaction submitted successfully!")
	})
	form.AddButton("Cancel", func() {
		pwrap.Pages.AddAndSwitchToPage("account", buildAccountPage(app, pwrap, wallet), true)
	})

	form.SetBorder(true).SetTitle(" New Transaction ").SetBackgroundColor(tcell.ColorDefault)

	return form
}

func buildMiningPage(app *tview.Application, pwrap PageWrapper, wallet *Wallet) *tview.Flex {
	text := tview.NewTextView()
	text.SetBorder(true).SetTitle(" Mining Status ").SetBackgroundColor(tcell.ColorDefault)
	text.SetDynamicColors(true)
	text.SetText("[yellow]Mining functionality coming soon!\n\n[white]Use the 'alpine mine' command to mine blocks:\n\n  alpine mine --server " + serverURL + " --continuous")

	backButton := tview.NewButton("Back to Account").SetSelectedFunc(func() {
		pwrap.Pages.AddAndSwitchToPage("account", buildAccountPage(app, pwrap, wallet), true)
	})

	flex := tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(text, 0, 1, false).
		AddItem(backButton, 1, 0, true)

	return flex
}

func showError(app *tview.Application, pwrap PageWrapper, message string) {
	modal := tview.NewModal().
		SetText(message).
		AddButtons([]string{"OK"}).
		SetDoneFunc(func(buttonIndex int, buttonLabel string) {
			pwrap.Switch("account")
		})

	pwrap.Pages.AddAndSwitchToPage("error", modal, true)
}

func showSuccess(app *tview.Application, pwrap PageWrapper, message string) {
	modal := tview.NewModal().
		SetText(message).
		AddButtons([]string{"OK"}).
		SetDoneFunc(func(buttonIndex int, buttonLabel string) {
			pwrap.Switch("account")
		})

	pwrap.Pages.AddAndSwitchToPage("success", modal, true)
}
