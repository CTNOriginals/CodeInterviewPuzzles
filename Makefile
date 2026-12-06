include .make/main.mk


rungo: ##@ run Run the golang program
	cd ./go &&\
	wgo run .

runc: ##@ C run c
	wgo -cd ./c -xfile .exe gcc ./main.c :: ./a.exe
