VELDA_PACK ?= /home/phucle/Desktop/velda-pack/cli/velda-pack
SERVICES   := web auth feed search notify

.PHONY: wasm standalone clean

wasm:
	@mkdir -p dist
	@for s in $(SERVICES); do \
		$(VELDA_PACK) build go ./services/$$s --target velda-container -o ./dist/pulse-$$s.wasm; \
	done
	@ls -lh dist/pulse-*.wasm

standalone:
	@mkdir -p dist
	@for s in $(SERVICES); do \
		$(VELDA_PACK) build go ./services/$$s --target standalone -o ./dist/pulse-$$s-standalone; \
	done
	@ls -lh dist/pulse-*-standalone

clean:
	rm -rf dist
