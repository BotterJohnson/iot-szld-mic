ifeq ($(OS),Windows_NT)
PYTHON ?= python
else
PYTHON ?= python3
endif

.PHONY: gen contracts model api rpc swagger
gen contracts model api rpc swagger:
	$(PYTHON) -B scripts/generate.py $@ $(if $(SERVICE),--service "$(SERVICE)") $(if $(TABLE),--table "$(TABLE)")
