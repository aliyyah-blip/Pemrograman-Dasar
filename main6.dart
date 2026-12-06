void main() {
  // 1. Memanggil fungsi biasa
  var hasilPenjumlahan = tambah(2, 3);
  print("Hasil penjumlahan: $hasilPenjumlahan");

  // 2. Parameter posisi
  sapa("Ellie");

  // 3. Parameter opsional posisi
  sapaLengkap("Ellie", "Selamat pagi");

  // 4. Parameter bernama
  tampilkanProfil(nama: "Ellie", umur: 19);

  // 5. Fungsi tanpa nilai kembali (void)
  cetakHello();

  // 6. Fungsi sebagai objek
  var hasil = hitung(4, 5, (a, b) => a * b);
  print("Hasil perkalian: $hasil");

  // 7. Fungsi anonim
  var salam = () {
    print("Halo Dunia!");
  };
  salam();

  // 8. Fungsi Lambda
  print("Hasil lambda: ${kali(3, 4)}");

  // 9. Fungsi rekursif
  print("Hasil faktorial: ${faktorial(5)}");
}

// Fungsi dengan nilai kembali
int tambah(int a, int b) {
  return a + b;
}

// Parameter posisi
void sapa(String nama) {
  print("Halo, $nama!");
}

// Parameter opsional posisi
void sapaLengkap(String nama, [String? sapaan]) {
  print("${sapaan ?? 'Halo'}, $nama!");
}

// Parameter bernama
void tampilkanProfil({
  required String nama,
  required int umur,
}) {
  print("Nama: $nama, Umur: $umur");
}

// Fungsi tanpa nilai kembali
void cetakHello() {
  print("Hello World");
}

// Fungsi sebagai objek
int hitung(int x, int y, int Function(int, int) operasi) {
  return operasi(x, y);
}

// Fungsi Lambda (Arrow Function)
int kali(int a, int b) => a * b;

// Fungsi rekursif
int faktorial(int n) {
  if (n <= 1) return 1;
  return n * faktorial(n - 1);
}