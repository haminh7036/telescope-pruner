.PHONY: build install uninstall clean

build:
	CGO_ENABLED=0 go build -ldflags="-s -w" -o telescope-pruner .

install: build
	sudo cp telescope-pruner /usr/local/bin/
	sudo cp telescope-pruner.service /etc/systemd/system/
	sudo cp telescope-pruner.timer /etc/systemd/system/
	sudo systemctl daemon-reload
	sudo systemctl enable telescope-pruner.timer
	@echo "Installed. Timer will trigger 30s after next boot."
	@echo "To start now: sudo systemctl start telescope-pruner.service"

uninstall:
	-sudo systemctl disable telescope-pruner.timer
	-sudo systemctl stop telescope-pruner.timer
	sudo rm -f /usr/local/bin/telescope-pruner
	sudo rm -f /etc/systemd/system/telescope-pruner.service
	sudo rm -f /etc/systemd/system/telescope-pruner.timer
	sudo systemctl daemon-reload
	@echo "Uninstalled."

clean:
	rm -f telescope-pruner
