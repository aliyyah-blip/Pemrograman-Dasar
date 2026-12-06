// 1. CLASS DAN OBJECT
class Person {
  String name;
  int age;

  Person(this.name, this.age);

  void greet() {
    print('Halo, nama saya $name, usia $age tahun');
  }
}

// 2. CONSTRUCTOR
class Car {
  String brand;
  String model;

  // Constructor biasa
  Car(this.brand, this.model);

  // Named Constructor
  Car.electric(String model)
      : brand = 'Tesla',
        model = model;
}

class Point {
  final int x;
  final int y;

  // Constructor dengan Initializer List
  Point(int x, int y)
      : x = x,
        y = y {
    print('Point created at ($x, $y)');
  }
}

// 3. INHERITANCE (PEWARISAN)
class Animal {
  void eat() {
    print('Makan...');
  }
}

class Cat extends Animal {
  void meow() {
    print('Meow!');
  }
}

class Dog extends Animal {
  @override
  void eat() {
    super.eat();
    print('Dog is eating...');
  }
}

// 4. MIXINS
mixin Flyable {
  void fly() {
    print('Terbang...');
  }
}

class Bird with Flyable {}

// 5. ENKAPSULASI
class BankAccount {
  String _accountNumber;

  BankAccount(this._accountNumber);

  String get accountNumber =>
      '****${_accountNumber.substring(_accountNumber.length - 4)}';
}

// 6. POLYMORPHISM
class AnimalSound {
  void makeSound() {
    print('Suara hewan...');
  }
}

class DogSound extends AnimalSound {
  @override
  void makeSound() {
    print('Guk guk!');
  }
}

// 7. ABSTRACT CLASS
abstract class Shape {
  void draw();
}

class Circle extends Shape {
  @override
  void draw() {
    print('Menggambar lingkaran...');
  }
}

// 8. INTERFACE
class FlyableInterface {
  void fly() {
    print('Terbang...');
  }
}

class Airplane implements FlyableInterface {
  @override
  void fly() {
    print('Pesawat terbang...');
  }
}

// PROGRAM UTAMA
void main() {
  print('=== 1. CLASS DAN OBJECT ===');
  var person1 = Person('Alice', 25);
  person1.greet();

  print('\n=== 2. CONSTRUCTOR ===');
  var car1 = Car('Toyota', 'Avanza');
  print('${car1.brand} ${car1.model}');

  var tesla = Car.electric('Model 3');
  print('${tesla.brand} ${tesla.model}');

  var point = Point(10, 20);

  print('\n=== 3. INHERITANCE ===');
  var cat = Cat();
  cat.eat();
  cat.meow();

  var dog = Dog();
  dog.eat();

  print('\n=== 4. MIXINS ===');
  var bird = Bird();
  bird.fly();

  print('\n=== 5. ENKAPSULASI ===');
  var account = BankAccount('1234567890');
  print(account.accountNumber);

  print('\n=== 6. POLYMORPHISM ===');
  AnimalSound animal1 = AnimalSound();
  AnimalSound animal2 = DogSound();

  animal1.makeSound();
  animal2.makeSound();

  print('\n=== 7. ABSTRACT CLASS ===');
  var circle = Circle();
  circle.draw();

  print('\n=== 8. INTERFACE ===');
  var airplane = Airplane();
  airplane.fly();
}