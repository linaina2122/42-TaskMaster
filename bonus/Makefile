NAME_D = taskmasterd
NAME_CTL = taskmasterctl

build:
	go build -o $(NAME_D) ./Taskmasterd/main
	go build -o $(NAME_CTL) ./Taskmasterctl

clean:
	sudo rm -rf *.txt *.log

fclean: clean
	sudo rm -rf $(NAME_D) $(NAME_CTL)

re: fclean build