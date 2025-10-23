Запуск: 
1. go build -o mygrep.exe 
2. .\mygrep.exe -mode worker -port 8081 (терминал 1)
3. .\mygrep.exe -mode worker -port 8082 (терминал 2)
4. .\mygrep.exe -mode worker -port 8083 (терминал 3)

Терминал 4:
5. .\mygrep.exe -mode coordinator -pattern "error" -file app.log -nodes "localhost:8081,localhost:8082,localhost:8083"

   Line 2: error connecting to database
   --
   Line 4: error reading config
   --
   Line 6: error writing log

$ grep "error" app.log
Line 2: error connecting to database
Line 4: error reading config
Line 6: error writing log


6. .\mygrep.exe -mode coordinator -pattern "error" -file app.log -nodes "localhost:8081,localhost:8082,localhost:8083" -i
  
   Line 2: error connecting to database
   --
   Line 4: error reading config
   --
   Line 6: error writing log
   --
   Line 8: ERROR writing log
   
$ grep -i "error" app.log
   Line 2: error connecting to database
   Line 4: error reading config
   Line 6: error writing log
   Line 8: ERROR writing log

7. .\mygrep.exe -mode coordinator -pattern "error" -file app.log -nodes "localhost:8081,localhost:8082,localhost:8083" -n -i 
   2:Line 2: error connecting to database
   --
   4:Line 4: error reading config
   --
   6:Line 6: error writing log
   --
   8:Line 8: ERROR writing log

$ grep -i -n "error" app.log
2:Line 2: error connecting to database
4:Line 4: error reading config
6:Line 6: error writing log
8:Line 8: ERROR writing log


8. .\mygrep.exe -mode coordinator -pattern "error" -file app.log -nodes "localhost:8081,localhost:8082,localhost:8083" -i -A 1

   Line 2: error connecting to database
   Line 3: user login successful
   Line 4: error reading config
   Line 5: backup completed
   Line 6: error writing log
   Line 7: system shutdown
   Line 8: ERROR writing log

$ grep -i -A 1 "error" app.log
Line 2: error connecting to database
Line 3: user login successful
Line 4: error reading config
Line 5: backup completed
Line 6: error writing log
Line 7: system shutdown
Line 8: ERROR writing log

9. .\mygrep.exe -mode coordinator -pattern "error" -file app.log -nodes "localhost:8081,localhost:8082,localhost:8083" -i -B 1
   Line 1: system started
   Line 2: error connecting to database
   Line 3: user login successful
   Line 4: error reading config
   Line 5: backup completed
   Line 6: error writing log
   Line 7: system shutdown
   Line 8: ERROR writing log

$ grep -i -B 1 "error" app.log
Line 1: system started
Line 2: error connecting to database
Line 3: user login successful
Line 4: error reading config
Line 5: backup completed
Line 6: error writing log
Line 7: system shutdown
Line 8: ERROR writing log

10. .\mygrep.exe -mode coordinator -pattern "error" -file app.log -nodes "localhost:8081,localhost:8082,localhost:8083" -i -c
     4

$ grep -i -c "error" app.log
4

11. .\mygrep.exe -mode coordinator -pattern "Line 6: error writing log" -file app.log -nodes "localhost:8081,localhost:8082,localhost:8083" -F
    Line 6: error writing log

$ grep -F "Line 6: error writing log" app.log
Line 6: error writing log

12. .\mygrep.exe -mode coordinator -pattern "error" -file app.log -nodes "localhost:8081,localhost:8082,localhost:8083" -A 1 -B 1   
    Line 1: system started
    Line 2: error connecting to database
    Line 3: user login successful
    Line 4: error reading config
    Line 5: backup completed
    Line 6: error writing log
    Line 7: system shutdown

$ grep -A 1 -B 1 "error" app.log
Line 1: system started
Line 2: error connecting to database
Line 3: user login successful
Line 4: error reading config
Line 5: backup completed
Line 6: error writing log
Line 7: system shutdown



