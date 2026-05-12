package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"
)

/*
type Notifier interface {
	Send(message string) error
}

type EmailNotifier struct{
	Message []string
}



func (e *EmailNotifier) Send(message string) error{
	if len(message) == 0{
		return errors.New("message is empty")
	}
	e.Message = append(e.Message, message)
	return nil

}

type SmsNotifier struct{
	Message []string
}

func (s *SmsNotifier) Send(message string) error{
	if len(message) < 5{
		return errors.New("invalid sms")
	}
	s.Message = append(s.Message, message)
	return nil

}

type TelegrammNotifier struct{
	Message []string
}

func (t *TelegrammNotifier) Send(message string) error{
	t.Message = append(t.Message, message)
	return nil
}

type Storage struct {
	data map[string]interface{}
}

func (s *Storage) Set(key string, value interface{}){
	if s.data == nil{
		s.data = make(map[string]interface{})
	}
	s.data[key] = value
}


func (s *Storage) Get(key string)(interface{}, bool) {
	val, ok := s.data[key]
	return val, ok
}



func SendAll(notifiers []Notifier, message string) []error{
	var slErr []error
	for _, notif := range notifiers{
		err := notif.Send(message)
		if err != nil{
			slErr = append(slErr, err)
		}

	}
	return slErr

}

func main() {
	st := Storage{data: make(map[string]interface{})}

	email := &EmailNotifier{}
	sms := &SmsNotifier{}
	tg := &TelegrammNotifier{}

	st.Set("email", email)
	st.Set("sms", sms)
	st.Set("tg", tg)

	eVal, _ := st.Get("email")
	sVal, _ := st.Get("sms")
	tVal, _ := st.Get("tg")

	emailN := eVal.(*EmailNotifier)
	smsN := sVal.(*SmsNotifier)
	tgN := tVal.(*TelegrammNotifier)

	notifiers := []Notifier{emailN, smsN, tgN}

	errs := SendAll(notifiers, "hi")

	fmt.Println("Errors:")

	for _, err := range errs{
		fmt.Println(err)
	}

	fmt.Println("nEmail logs:", emailN.Message)
	fmt.Println("nSms logs:", smsN.Message)
	fmt.Println("nTg logs:", smsN.Message)
}
*/

/*

type Payment interface {
    Pay(amount int) error
}

type CardPayment struct{}

func (card *CardPayment) Pay(amount int) error {
	if amount <= 0{
		return errors.New("invalid amount")
	}
	fmt.Println("payd by card x")
	return nil
}

type CashPayment struct{}

func (cash *CashPayment) Pay(amount int) error{
	if amount > 1000{
		return errors.New("too much cash")
	}
	fmt.Println("payd by cash x")
	return nil
}


type CryptoPayment struct{}

func (crypto *CryptoPayment) Pay(amount int) error{
	fmt.Println("payd by crypto wallet x")
	return nil
}

func PayAll(payments []Payment, amount int) []error{
	var slErrors []error

	for _, pay := range payments{
		err := pay.Pay(amount)
		if err != nil{
			slErrors = append(slErrors, err)
		}
	}
	return slErrors
}

func main() {
	card := &CardPayment{}
	cash := &CashPayment{}
	crypt := &CryptoPayment{}

	payment := []Payment{card, cash, crypt}
	PayAll(payment, 500)


}
*/
/*
type Sender interface{
	Send(message string) error
}

type EmailSender struct{
	Message []string
}

func (e *EmailSender) Send(message string) error{
	if message == ""{
		return errors.New("Message is empty")
	}
	e.Message = append(e.Message, message)
	return nil
}

type SmsSender struct{
	Message []string
}

func (s *SmsSender) Send(message string) error{
	if len(message) < 5{
		return errors.New("invalid message")
	}
	s.Message = append(s.Message, message)
	return nil
}


type PushSender struct{
	Message []string
}

func (p *PushSender) Send(message string) error{
	p.Message = append(p.Message, message)
	return nil
}

func SendAll(senders []Sender, message string) []error{
	var slErrors []error
	for _, sender := range senders{
		err := sender.Send(message)
		if err != nil{
			slErrors = append(slErrors, err)
		}
	}
	return slErrors
}

func main() {
	email := &EmailSender{}
	sms := &SmsSender{}
	push := &PushSender{}

	notify := []Sender{email, sms, push}

	fmt.Println(SendAll(notify, "Hello"))

	fmt.Println("Email", email.Message)
	fmt.Println("Sms", sms.Message)
	fmt.Println("Push", push.Message)
}
*/

/*
type PaymentMethod interface {
	Pay(amount int) error
	GetName() string
}

type Card struct{
	Name string
}

func (cr *Card) Pay(amount int) error{
	if amount <= 0{
		return errors.New("amount is zero")
	}
	return nil
}

func (cr *Card) GetName() string{
	return cr.Name
}

type Cash struct{
	Name string
}

func (csh *Cash) Pay(amount int) error{
	if amount > 100{
		return errors.New("limit exeeded")
	}
	return nil
}

func (csh *Cash) GetName() string{
	return csh.Name
}

type Crypto struct{
	Name string
}

func (cr *Crypto) Pay(amount int) error{
	return nil
}

func (cr *Crypto) GetName() string{
	return cr.Name
}

type PaymentStorage struct {
	methods map[string]PaymentMethod
}

func (pSt *PaymentStorage) Add(method PaymentMethod){
	if pSt.methods == nil{
		pSt.methods = make(map[string]PaymentMethod)
	}


	pSt.methods[method.GetName()]=method
}

func (pSt *PaymentStorage) Pay(name string, amount int) error{
	if len(name) == 0{
		return errors.New("name is empty")
	}

	if amount <= 0{
		return errors.New("amount is zero")
	}

	pm, ok := pSt.methods[name]
	if !ok{
		return errors.New("method not found")
	}

	err :=pm.Pay(amount)
	if err != nil{
		return fmt.Errorf("got err on paying. %w", err)
	}

	return nil
}

func (pSt *PaymentStorage) PayAll(amount int) []error{
	var slErrs []error
	if amount == 0{
		slErrs = append(slErrs, errors.New("invalid amount"))
		return slErrs
	}

	for _, v := range pSt.methods {
		err := v.Pay(amount)
		if err != nil {
			slErrs = append(slErrs, fmt.Errorf("got err on payment method: %s, err: %w",v.GetName(), err))
		}
	}

	return slErrs
}












/*
type Logger interface {
	Log(message string) error
	GetLevel() string
}

type InfoLogger struct{}


func (inf *InfoLogger) Log(message string) error{

	fmt.Println("level info", message)
	return nil
}

func (inf *InfoLogger) GetLevel() string{
	return "info"
}


type ErrorLogger struct{}

func (err *ErrorLogger) Log(message string) error{
	if len(message) == 0{
		return errors.New("message is empty")
	}
	fmt.Println("level error", message)
	return nil
}

func (err *ErrorLogger) GetLevel() string{
	return "error"
}

type DebugLogger struct{}

func (dbg *DebugLogger) Log(message string) error{
	if len(message) < 5{
		return errors.New("invalid message")
	}
	fmt.Println("level debug", message)
	return nil
}

type LoggerStorage struct {
	loggers map[string]Logger
}

func (lS *LoggerStorage) Add(logger Logger){

}

func (lS *LoggerStorage) Log(level, message string) error{

}

func (lS *LoggerStorage) LogAll(message string) []error{

}
*/

/*
	words := []string{"go", "go", "java", "go", "python"}

	mapa := make(map[string]int)

	for _, value := range words{
		mapa[value]++
	}
	fmt.Println(mapa)
*/
/*
	scores := map[string]int{
	"A": 10,
	"B": 50,
	"C": 30,
	}
	maxCount := 0
	winner := ""

	for key, value := range scores{
		if value > maxCount{
			maxCount = value
			winner = key
		}
	}
	fmt.Println(winner, maxCount)
*/
/*
	products := map[string]int{
	"phone": 500,
	"laptop": 1200,
	"mouse": 50,
	}

	for key, value := range products{
		if value > 100{
			fmt.Println(key, value)
		}
	}
*/
/*
	names := []string{"Ali", "Azam", "Bob", "Ben"}


	mapa2 := make(map[string][]string)
	for _, name := range names{
		key := string(name[0])
		mapa2[key] = append(mapa2[key], name)
	}
	fmt.Println(mapa2)
*/
/*
type Delivery interface {
	Deliver(address string) error
	GetType() string
}

type Courier struct{}

func (c *Courier) Deliver(address string) error{
	if len(address) == 0{
		return errors.New("address is empty")
	}
	fmt.Println("Courier deliver to: ", address)
	return nil
}

func(c *Courier) GetType() string{
	return "courier"
}

type Pickup struct{}

func(p *Pickup) Deliver(address string) error{
	fmt.Println("Pickup deliver to: ", address)
	return nil
}

func (p *Pickup) GetType() string{
	return "pickup"
}

type Drone struct{}

func (d *Drone) Deliver(address string) error{
	if len(address) < 5{
		return errors.New("invlid address")
	}
	fmt.Println("Drone deliver to: ", address)
	return nil
}

func (d *Drone) GetType() string{
	return "drone"
}

func ProcessDelivery(d Delivery, address string){
	err := d.Deliver(address)
	if err != nil{
		fmt.Println("Error", err)
		return

	}
	fmt.Println(d.GetType())
}

func main() {

	deliveries := make(map[string]Delivery)

	deliveries["cour"] = &Courier{}
	deliveries["pick"] = &Pickup{}
	deliveries["dron"] = &Drone{}



	for _, dl := range deliveries{
		ProcessDelivery(dl, "Dushanbe")
	}

	//ProcessDelivery(deliveries["cour"], "Kulyab")
*/
/*
func main() {
	file, err := os.Open("test.txt")
	if err != nil{
		fmt.Println("Ошибка открытия файла", err)
		return
	}

	defer file.Close()

	scanner := bufio.NewScanner(file)
	var data [] string
	for scanner.Scan() {
		data = append(data, scanner.Text())
		fmt.Println("Прочитанно", scanner.Text())
	}
	 for i := len(data) - 1; i >= 0; i -- {
   	fmt.Println(data[i])
 }
}

*/
/*
func main() {
	file, err := os.Open("test.txt")
	if err != nil{
		fmt.Println("Ошибка при открытии файла", err)
		return
	}

	file2, err := os.Create("buffered_output.txt")
        if err != nil {
                fmt.Println("Ошибка создания файла:", err)
                return
        }
        defer file.Close()

	new, err := io.Copy(file2, file)
	if err != nil{
		fmt.Println("Ошибка при копировании", err)
		return
	}
	fmt.Println(new)
}
*/
/*
func main() {
	file, err := os.OpenFile("test.txt", os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil{
		fmt.Println("Ошибка при открытии", err)
		return
	}
	_, err = file.WriteString("test \n")
	if err != nil{
		fmt.Println("Ошибка при написании")
		return
	}
*/

/*
func main() {
	file, err := os.Open("fireFox.txt")
	if err != nil {
		fmt.Println("Ошибка при чтении файла")
		return
	}
	defer file.Close()

	newFile, err := os.OpenFile("copyFile.txt", os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0666)
	if err != nil {
		fmt.Println("Ошибка при создании файла")
		return
	}
	defer newFile.Close()

	cop, err := io.Copy(newFile, file)
	if err != nil {
		fmt.Println("Ошибка пи копии файла")
		return
	}
	fmt.Println(cop)
}
*/
/*

 func main() {
		reader := bufio.NewsReader(os.Stdin)

	for{
		fmt.Println("Введите команду: ")
		fmt.Println("1.Добавить задачу")
		fmt.Println("2.Показать задачу")
		fmt.Println("0.Выйти")
		fmt.Print("")
		fmt.Scan(&input)

		var choice int

		fmt.Scan(&choice)

		switch choice{
		case 1:
			fmt.Print("Выберите задачу: ")

			reader.ReadString('\n')

			task, _ := reader.ReadString('\n')
			task = strings.TrimSpace(task)

			err := addTask(task)
			if err != nil{
				fmt.Println("Error:", err)
				continue
			}

			fmt.Println("Taks added")

		}case 2:
			err := showTask()
			if err != nil{
				fmt.Println("Error: ", err)
			}case 3:
				fmt.Println("Exit...")
				return

			default:
				fmt.Println("Invalid choice")
	}
 }

 func addTask(task string){
	file, err := os.OpenFile(fileName, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil{
		fmt.Println("Ошибк при создании файла")
	}
	defer file.Close()

	_, err := file.WriteString(task + '\n')
	if err != nil{
		fmt.Println("Ошибка при записи")
		return err
	}
 }

 func showTask() {
	file, err := os.Open(fileName) {
		if err != nil{
			return err
		}
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	fmt.Println('\n')

	index := 1

	for scanner.Scan() {
		fmt.Println("%d. %s\n", index, scanner.Text())
		index++
	}

	return scanner.Err()
 }
*/

// 1
/*

func main() {


	Contains([]int{1,2,3}, 2)
	Contains([]string{"go", "java"}, "go")
}
func Contains[T comparable] (items []T, value T) bool{
	for _, val := range items{
		if val == value{
			fmt.Println(true)
			return true
		}
	}
	fmt.Println(false)
	return false
}
*/

// 2
/*

func Min1[T int | float64](a, b T) {
	if a < b{
		fmt.Println(a)
		return
	}
	fmt.Println(b)
}

func main() {
	Min1(10, 2)
	Min1(2.4, 1.4)
}
*/

/*
func main() {
	file, err := os.Open("grades.txt")
	if err != nil {
		fmt.Println("Ошибка при открытии файла")
		return
	}
	defer file.Close()

	mp := make(map[string]int)
	scanner := bufio.NewScanner(file)



	for scanner.Scan() {
		line := scanner.Text()
		gradesInfo := strings.Fields(line)

		if len(gradesInfo) != 2{
			continue
		}

		name := gradesInfo[0]

		grade, err := strconv.Atoi(name)
		if err != nil{
			fmt.Println("Ошибка во время прсинга", err)
			continue
		}

		mp[name] = grade


	}

	for key, value := range mp{
		if value >= 60{
			fmt.Printf(`Имя: %s возраст: %d`, key, value)
		}
	}

}
*/
/*
type User struct {
  Name   string
  Role   string
  Active bool
}

func CanAccess(user User, requiredRole string) error{
	if !user.Active{
		return errors.New("Пользователь не активен")
	}

	if user.Role != requiredRole{
		return errors.New("invalid role")
	}
	return nil
}

func main() {

	user := User{
		Name: "Ali",
		Role: "manager",
		Active: true,
	}
	fmt.Println(CanAccess(user, "audit"))
	fmt.Println(CanAccess(user, "manager"))
}
*/

// 1

/*

type Order struct {
	ID        int
 	Customer  string
 	Products  []string
 	Total     float64
 	CreatedAt time.Time
}

func AddOrders(order Order, id int, customer string, products []string, total float64, createdAt time.Time)  []Order{

	slOrders := []Order

	if order.ID == 0{
		fmt.Println("ID is empty")
		return []Order
	}
	order.ID == id


	if len(order.Customer) == 0{
		fmt.Println("Customer is empty")
		return []Order
	}
	order.customer = customer


	if len(order.Products) == 0{
		fmt.Println("Products is empty")
		return []Order
	}
	order.Products = products


	if order.total < 1.0{
		fmt.Println("total is empty")
		return []Order
	}
	order.total = total


	if len(order.CreatedAt) == 0{
		fmt.Println("CreatedAt is empty")
		return []Order
	}
	order.CreatedAt = createdAt

	slOrder = append(slOrder, order)

	return slOrder

}

func GetOrders(orders []Order) {
	for _, value := range orders{
		fmt.Println(value)
	}
}

func ExpensiveOrder(orders []Order)float64, int{
	expensive := 0
	expensiveID := 0
	for _, value := range orders{
		if value.Total > float64(expensive)
		expensive = value.Total
		value.ID = expensiveID
	}
	fmt.Println(expensiveID, expensive)
	return expensive, expensiveID
}

func TotalSumOfOrders(orders []Order)float64{
	sum := 0
	for _, value := range orders{
		sum += int(value.Total)
	}
	fmt.Println(float64(sum))
	return float64(sum)
}

func RichCustomer(orders []Order) string{
	lenOfProducts := 0

	customerName := ""

	for _, value := range orders{
		if len(value.Products) > lenOfProducts{
			lenOfProducts = len(value.Products)
			customerName = value.Customer
		}
	}
	fmt.Println(customerName)
	return customerName
}

func main() {
	file, err := os.OpenFile("orders.txt", O_WRONLY, O_RDONLY, O_TRUNC, 0666)
	if err != nil{
		fmt.Println("Ошибка при создании файла")
	}
	file.WriteString()

	orders := []Order{}

	AddOrders(orders, 1, "Ali", ["apple"], 12.5, "2026-05-09 19:32")

	GetOrders(orders)

	totalSum := TotalSumOfOrders()
	richOrder := RichCustomer(orders)
}
*/

// 2
/*
func main() {
	file, err := os.Open("logs.txt")
	if err != nil{
		fmt.Println("Ошибка при открытии файла")
	}

	defer file.Close()

	scanner := bufio.NewScanner(file)
	data := make(map[string]int)

	for scanner.Scan(){
		line := scanner.Text()
		field := strings.Field(line)
		if len(field) != 2{
			continue
		}
		nameOfLog := field[0]

		data[nameOfLog]++
	}
	maxCount := 0
	log := ""
	for key, value := range data{
		if value > maxCount{
			maxCount = value
			log = key
		}
	}
	fmt.Println(key, maxCount)
}
*/
/*
type Movie struct {
	ID          int
	Title       string
	Genres      []string
	Rating      float64
	ReleaseYear int
}

func AddMovie(movies []Movie, movie Movie)([]Movie, error){

	if movie.ID == 0{
		return []Movie{}, errors.New("ID is empty")
	}

	if len(movie.Title) == 0{
		return []Movie{}, errors.New("title is empty")
	}

	if len(movie.Genres) == 0{
		return []Movie{}, errors.New("Genres is empty")
	}

	if movie.Rating < 0.0 || movie.Rating > 10.0{
		return []Movie{}, errors.New("invalid rating")
	}

	if movie.ReleaseYear < 1900 {
		return []Movie{}, errors.New("invalid releaseYear")
	}

	movies = append(movies, movie)
	return newSlice, nil

}

func GetMovies(movies []Movie){
	for _, value := range movies{
		fmt.Println(value)
	}
}

func BestMovies(movies []Movie) (float64, int){
	bestRating := 0.0
	idOfBest := 0
	for _, value := range movies{
		if value.Rating > bestRating{
			bestRating = value.Rating
			idOfBest = value.ID
		}
	}
	return bestRating, idOfBest
}

func TotalRating(movies []Movie) float64{
	sumOfRating := 0.0
	for _, value := range movies{
		sumOfRating += value.Rating
	}
	return sumOfRating
}

func MostGenresMovie(movies []Movie) (string, int){
	mostGenre := 0
	nameOfMostGenre := ""
	for _, value := range movies{
		if len(value.Genres) > mostGenre{
			mostGenre = len(value.Genres)
			nameOfMostGenre = value.Title
		}
	}
	return nameOfMostGenre, mostGenre
}

func main() {
		movies := []Movie{
		{
			ID:          1,
			Title:       "Interstellar",
			Genres:      []string{"Sci-Fi", "Drama"},
			Rating:      9.5,
			ReleaseYear: 2014,
		},
		{
			ID:          2,
			Title:       "Titanic",
			Genres:      []string{"Drama"},
			Rating:      9.0,
			ReleaseYear: 1998,
		},

	}

	GetMovies(movies)



}
*/
/*
func main() {
	file, err := os.Open("logs.txt")
	if err != nil{
		fmt.Println("Ошибка при открытии файла")
		return
	}

	scanner := bufio.NewScanner(file)
	mapa := make(map[string]int)
	for scanner.Scan(){
		line := scanner.Text()
		field := strings.Fields(line)
		if len(field) != 2{
			continue

		}
		name := field[1]
		mapa[name]++
	}

	maxCount := 0
	nameOfLog := ""

	for key, value := range mapa{
		if value > maxCount{
			maxCount = value
			nameOfLog = key
		}
	}
	fmt.Println(nameOfLog, maxCount)
}
*/

//classwork
/*
type Task struct {
	ID        int
	Title     string
	Status    string        //new inProgress done
	Priority  int
	AssignedTo string
	CreatedAt time.Time
}

func AddTask(tasks []Task, task Task) ([]Task, error){

	if task.ID <= 0{
		return []Task{}, errors.New("Invalid ID")
	}

	if len(task.Title) == 0{
		return []Task{}, errors.New("title is empty")
	}

	if task.Status != "new" && task.Status != "inProgress" && task.Status != "done"{
		return []Task{}, errors.New("Invalid status")
	}

	if task.Priority < 1{
		return []Task{}, errors.New("Invalid priority")
	}

	if len(task.AssignedTo) == 0{
		return []Task{}, errors.New("AssignedTo is empty")
	}
	tasks = append(tasks, task)

	return tasks, nil

}

func GetTasks(tasks []Task){
	for _, value := range tasks{
		fmt.Println(value)
	}
}

func DoneTasks(tasks []Task)[]Task{
	DoneTsk := []Task{}
	for _, value := range tasks{
		if value.Status == "done"{
			DoneTsk = append(DoneTsk, value)
		}
	}
	return DoneTsk
}

func MaxPriority(tasks []Task) []Task{

	mxPriority := 0
	for _, value := range tasks{
		if value.Priority > mxPriority{
			mxPriority = value.Priority

		}
	}
	result := []Task{}

	for _, value := range tasks{
		if value.Priority == mxPriority{
			result = append(result, value)
		}

	}

	return result
}

func PersonWithManyTasks(tasks []Task) map[string]int{
	mapa := make(map[string]int)
	for _, value := range tasks{
		mapa[value.AssignedTo]++
	}
	fmt.Println(mapa)
	return mapa

}

func CountTasksForStatus(tasks []Task) map[string]int{
	data := make(map[string]int)
	for _, value := range tasks{
		data[value.Status]++
	}
	fmt.Println(data)
	return data
}

func WriteFunc(tasks []Task){
	file, err := os.OpenFile("myFile.txt", os.O_CREATE | os.O_WRONLY, 0644)
	if err != nil{
		fmt.Println("Ошибка при открытии файла")
	}

	defer file.Close()

	wrtr := bufio.NewWriter(file)

	for _, v := range tasks{
		wrtr.WriteString(fmt.Sprintf("ID: %d\n Title: %s\n Status: %s\n Priority: %d\n AssignedTo: %s\n CreatedAt: %s\n",
		 v.ID, v.Title, v.Status, v.Priority, v.AssignedTo, v.CreatedAt.Format(time.DateTime)))

	}
	wrtr.Flush()
}

func main(){


	tasks := []Task{}

	task1 := Task{
		ID: 1,
		Title: "GO",
		Status: "new",
		Priority: 10,
		AssignedTo: "Farrukh",
		CreatedAt: time.Now(),

	}

	task2 := Task{
		ID: 2,
		Title: "php",
		Status: "done",
		Priority: 3,
		AssignedTo: "Ali",
		CreatedAt: time.Now(),
	}




	tasks, err := AddTask(tasks, task1)
	if err != nil{
		fmt.Println("Ошибка при создании таска")
	}
	fmt.Println(tasks)

	tasks, _ = AddTask(tasks, task2)
	fmt.Println(tasks)

	WriteFunc(tasks)


	data := CountTasksForStatus(tasks)
	fmt.Println(data)

	tasks = MaxPriority(tasks)
	fmt.Println(tasks)

}
	*/



/*
func ReadFile(fileName string){
	file, err := os.Open(fileName)
	if err != nil{
		fmt.Println("Ошибка при открытии файла")
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	userVisits := make(map[string]int)
	pageVists := make(map[string]int)
	for scanner.Scan() {
		line := scanner.Text()
		field := strings.Fields(line)
		if len(field) != 2{
			continue
		}

		user := field[0]
		userVisits[user]++

		page := field[1]
		pageVists[page]++
	}

	mostActiveUser := ""
	maxUserVisits := 0

	for user, count := range userVisits{
		if count > maxUserVisits{
			maxUserVisits = count
			mostActiveUser = user
		}
	}

	mostPopularPage := ""
	maxPageVisits := 0

	for page, count := range pageVists{
		if count > maxPageVisits{
			maxPageVisits = count
			mostPopularPage = page
		}
	}

	for user, count := range userVisits{
		fmt.Println(user, count)
	}

	for page, count := range pageVists{
		fmt.Println(page, count)
	}

	fmt.Printf("Most active user %s\n", mostActiveUser)
	fmt.Printf("Most popular page %s\n", mostPopularPage)



	reportFile, err := os.Create("report.txt")
	if err != nil{
		fmt.Println("Ошибка при создании файла")
		return
	}

	defer reportFile.Close()

	writer := bufio.NewWriter(reportFile)

	for user, count := range userVisits{
		writer.WriteString(fmt.Sprintf("%s %d\n", user, count))
	}

	for page, count := range pageVists{
		writer.WriteString(fmt.Sprintf("%s %d\n", page, count))
	}

	writer.WriteString(fmt.Sprintf("%d %s\n", mostActiveUser, maxUserVisits))

	writer.WriteString(fmt.Sprintf("%s %d\n", mostPopularPage, maxPageVisits))

	writer.Flush()

	fmt.Println("\nОтчет сохранен в report.txt")

}

func main() {
	ReadFile("copyFile.txt")
}



type Delivery interface {
	Calculate(weight float64) (float64, error)
}

type CarDelivery struct{}

type AirDelivery struct{}

type ExpressDelivery struct{}

func (c *CarDelivery) Calculate(weight float64) (float64, error){
	if weight <= 0{
		return 0, errors.New("invalid weight")
	}

	price := weight * 10

	return price, nil
}

func (a *AirDelivery) Calculate(weight float64)(float64, error){
	if weight <= 0{
		return 0, errors.New("invalid weight")
	}
	price := weight * 25
	if price < 100{
		price = 100
	}
	return price, nil

}

func (e *ExpressDelivery) Calculate(weight float64)(float64, error){
	if weight <= 0{
		return 0, errors.New("invalid weight")
	}

	if weight > 10{
		return 0, errors.New("price > 10")
	}

	price := weight * 40

	return price, nil
}

func CalculateAll(deliveries []Delivery, weight float64) ([]float64, []error){
	sliceFloat := []float64{}
	sliceError := []error{}
	for _, value := range deliveries{
		price, err := value.Calculate(weight)
		if err != nil{
			sliceError = append(sliceError, err)
			continue
		}
		sliceFloat = append(sliceFloat, price)
	}
	return sliceFloat, sliceError

}

func main() {
	deliviries := []Delivery{
		&CarDelivery{},
		&AirDelivery{},
		&ExpressDelivery{},
	}

	prices, errs := CalculateAll(deliviries, 12)
	if errs != nil{
		fmt.Println("Error from CalculateAll")
	}

	fmt.Println(prices)
	fmt.Println(errs)

}
	*/


/*
type Reader interface { 
	Read(path string) ([]string, error) 
}

type TxtReader struct{}

type CSVReader struct{}

func (t *TxtReader) Read(path string)([]string, error){
	if !strings.HasSuffix(path, ".txt"){
		return []string{}, errors.New("invalid type of file")
	}
	file, err := os.Open(path)
	if err != nil{
		fmt.Println("Ошибка при чтении файла")
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	sliceStr := []string{}
	for scanner.Scan() {
		line := scanner.Text()
		sliceStr = append(sliceStr, line)
	}
	return sliceStr, nil
}

func (csv *CSVReader) Read(path string) ([]string, error){
	if !strings.HasSuffix(path, ".csv"){
		return []string{}, errors.New("invalid type of file")
	}
	file, err := os.Open(path)
		if err != nil{
			return []string{}, errors.New("error for open file")
		}

	scanner := bufio.NewScanner(file)

	newSlice := []string{}
	for scanner.Scan() {
		line := scanner.Text()
		sliceSplit := strings.Split(line, ",")
		newSlice = append(newSlice, sliceSplit...)

	}
	return newSlice, nil
}

func ReadAll(readers []Reader, path string) [][]string{
	newSlice := [][]string{}
	for _, read := range readers{
		sl, err := read.Read(path)
		if err != nil{
			fmt.Println("error for reading")
			continue
		}
		newSlice = append(newSlice, sl)
	}
	return newSlice
}

func main() {
	file1 := []Reader{
		&CSVReader{},
	}
	sliceCSV := ReadAll(file1, "copy.csv")
	fmt.Println(sliceCSV)


	file2 := []Reader{
		&TxtReader{},
	}
	sliceTXT := ReadAll(file2, "report.txt")
	fmt.Println(sliceTXT)
}
	*/












