Операция	       Метод	 Маршрут	       Статус
Получение списка	get	    /samurai	       200
Получение самурая	get	    /samurai/{id}	   200
Регистрация	        post	/samurai	       201
Удаление	        delete	/samurai/{id}      204

## 1
[
    {
        "id": 1,
        "name": "Kenshin",
        "rank": "Master",
        "level": 99    
    },
    {
         "id": 2,
        "name": "Atsu",
        "rank": "Warrior",
        "level": 75  
    }
]
## 2
{
    "id": 1,
    "name": "Kenshin",
    "rank": "Master",
    "level": 99  
}
## 3
{
    "name": "Jin",
    "rank": "Ronin",
    "level": 97
}
## 4
{
    "id": 3,
    "name": "Jin",
    "rank": "Ronin",
    "level": 97
}
## 5
404

## 6
400

## 7
204
