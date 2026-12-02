include .make/main.mk


runc: ##@ C run c
	wgo -cd ./c -xfile .exe gcc ./main.c :: ./a.exe
