#include <stdio.h>
#include <time.h>

char* getTime() {
	time_t rawtime;
	struct tm * timeinfo;

	time(&rawtime);
	timeinfo = localtime(&rawtime);

	return asctime(timeinfo);
}


int solve(int input[], int len) {
	int scores[] = {};
	int top[] = {};

	for (int i = 0; i < len; i++) {
		printf("%d: %d\n", i, input[i]);
	}
	
	return 0;
}

int main() {
	printf("\n-- %s", getTime());
	
	int data[10] = {1, 2, 2, 3, 3, 3, 4, 4, 4, 4};
	int expect = 4 * 3 * 2;

	int result = solve(data, sizeof(data) / sizeof(data[0]));
	printf("%d = correct:%d\n", result, expect == result);
}
