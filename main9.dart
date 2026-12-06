import 'dart:async';

// 1. FUTURE
// Mengambil data dengan proses yang membutuhkan waktu
Future<String> fetchData() async {
  await Future.delayed(Duration(seconds: 2));
  return "Data berhasil diambil!";
}

// Menggunakan async dan await
Future<void> getData() async {
  print("Memulai pengambilan data...");

  String data = await fetchData();

  print(data);
}

// Menggunakan then
void getDataThen() {
  print("Mengambil data menggunakan then...");

  fetchData().then((data) {
    print(data);
  }).catchError((e) {
    print("Terjadi error: $e");
  });
}

// 2. STREAM
// Mengirim angka secara berurutan
Stream<int> countNumbers(int max) async* {
  for (int i = 1; i <= max; i++) {
    await Future.delayed(Duration(seconds: 1));
    yield i;
  }
}

// Menggunakan listen()
void streamListen() {
  print("\nMenggunakan listen:");

  countNumbers(5).listen((number) {
    print("Angka: $number");
  });
}

// 3. MAIN PROGRAM
Future<void> main() async {

  print("=== FUTURE ===");

  // Menggunakan await
  await getData();

  // Menggunakan then
  getDataThen();

  await Future.delayed(Duration(seconds: 3));

  print("\n=== STREAM ===");

  // Menggunakan listen
  streamListen();

  await Future.delayed(Duration(seconds: 6));

  // Menggunakan await for
  print("\nMenggunakan async/await for:");

  await for (int number in countNumbers(5)) {
    print("Angka: $number");
  }

  print("\nProgram selesai!");
}