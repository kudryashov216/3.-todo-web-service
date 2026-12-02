Задание:Практическое задание «Создание REST API‑сервиса (CRUD задач)»
Студент: Кудряшов Никита Александрович


Для создания задач через curl вам пондадобится PowerShell или CMD Windows. Пример создания задачи:
CMD - curl.exe -s -X POST -d '{\"title\":\"Work1\",\"done\":true}' http://localhost:8000/tasks 
PowerShell - Invoke-RestMethod -Method Post -Uri http://localhost:8000/tasks -ContentType "application/json" -Body '{"title":"Work1","done":true}'

Для просмотра списка задач вам надо прописать следующую команду:
CMD - curl.exe -s -X GET http://localhost:8000/tasks
PowerShell - Invoke-RestMethod -Method Get -URI http://localhost:8000/tasks

Для точечных операций использовать эндпоинт /tasks/?id=1 <- вместо единички указывать id задачи. Всего доступно 3 метода: GET,PUT,DELETE.
CMD - curl.exe -s -X GET -d http://localhost:8000/tasks/?id=1 - по данному методу получаете задачу по переданному id
PowerShell - Invoke-RestMethod -Method Get -URI http://localhost:8000/tasks/?id=1

CMD - curl.exe -s -X DELETE -d http://localhost:8000/tasks/?id=1 - данный метод удаляет из памяти задачу по переданному id
PowerShell - Invoke-RestMethod -Method DELETE -URI http://localhost:8000/tasks/?id=1

CMD - curl.exe -s -X PUT -d '{\"title\":\"WorkLife Balance\",\"done\":false}' http://localhost:8000/tasks/?id=1 - по данному методу обновляется задача в хранилище(памяти)
PowerShell - Invoke-RestMethod -Method PUT -Uri http://localhost:8000/tasks/?id=1 -ContentType "application/json" -Body '{"title":"Work1","done":true}'