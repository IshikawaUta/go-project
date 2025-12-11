document.addEventListener('DOMContentLoaded', (event) => {
    const themeToggle = document.getElementById('theme-toggle');
    const body = document.body;
    
    // Kunci penyimpanan lokal untuk mengingat mode terakhir pengguna
    const currentTheme = localStorage.getItem('theme') || 'dark-mode';

    // 1. Terapkan tema yang disimpan saat halaman dimuat
    body.classList.add(currentTheme);

    // 2. Tambahkan event listener pada tombol
    themeToggle.addEventListener('click', () => {
        let newTheme;

        // Logika sederhana: beralih antara dark-mode dan light-mode
        if (body.classList.contains('dark-mode')) {
            body.classList.remove('dark-mode');
            body.classList.add('light-mode');
            newTheme = 'light-mode';
            console.log("Switching to Light Mode...");
        } else {
            body.classList.remove('light-mode');
            body.classList.add('dark-mode');
            newTheme = 'dark-mode';
            console.log("Switching to Dark (Neon) Mode...");
        }

        // 3. Simpan pilihan tema ke Local Storage
        localStorage.setItem('theme', newTheme);
    });
});