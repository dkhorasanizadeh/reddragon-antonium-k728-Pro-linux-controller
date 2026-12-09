PREFIX ?= $(HOME)/.local

.PHONY: install uninstall

install:
	go build -o reddragon .
	install -Dm755 reddragon $(PREFIX)/bin/reddragon
	mkdir -p $(PREFIX)/share/applications
	sed "s|@BIN@|$(PREFIX)/bin/reddragon|" reddragon.desktop.in > $(PREFIX)/share/applications/reddragon.desktop
	-update-desktop-database $(PREFIX)/share/applications

uninstall:
	rm -f $(PREFIX)/bin/reddragon $(PREFIX)/share/applications/reddragon.desktop
