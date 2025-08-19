<script setup>
import { ref, onMounted, watch, computed } from 'vue'


const programList = ref([])
const page = ref(1)
const limit = ref(5)
const total = ref(0)
const bolumFilter = ref('')
const univFilter = ref('')
const sehirFilter = ref('')
const fakulFilter = ref('')
const yilFilter = ref('')
const kategoriFilter = ref('')
const siraFilter = ref('')
const alanFilter = ref([])
const minRank = ref('')
const maxRank = ref('')
const minPuan = ref('')
const maxPuan = ref('')
const ucretFilter = ref([])
const kurumFilter = ref([])


const sehirler = [
  'Adana',
  'Adıyaman',
  'Afyonkarahisar',
  'Ağrı',
  'Aksaray',
  'Amasya',
  'Ankara',
  'Antalya',
  'Ardahan',
  'Artvin',
  'Aydın',
  'Balıkesir',
  'Bartın',
  'Batman',
  'Bayburt',
  'Bilecik',
  'Bingöl',
  'Bitlis',
  'Bolu',
  'Burdur',
  'Bursa',
  'Çanakkale',
  'Çankırı',
  'Çorum',
  'Denizli',
  'Diyarbakır',
  'Düzce',
  'Edirne',
  'Elazığ',
  'Erzincan',
  'Erzurum',
  'Eskişehir',
  'Gaziantep',
  'Giresun',
  'Gümüşhane',
  'Hakkâri',
  'Hatay',
  'Iğdır',
  'Isparta',
  'İstanbul',
  'İzmir',
  'Kahramanmaraş',
  'Karabük',
  'Karaman',
  'Kars',
  'Kastamonu',
  'Kayseri',
  'Kırıkkale',
  'Kırklareli',
  'Kırşehir',
  'Kilış',
  'Kocaeli',
  'Konya',
  'Kütahya',
  'Malatya',
  'Manisa',
  'Mardin',
  'Mersin',
  'Muğla',
  'Muş',
  'Nevşehir',
  'Niğde',
  'Ordu',
  'Osmaniye',
  'Rize',
  'Sakarya',
  'Samsun',
  'Siirt',
  'Sinop',
  'Sivas',
  'Şırnak',
  'Tekirdağ',
  'Tokat',
  'Trabzon',
  'Tunceli',
  'Uşak',
  'Van',
  'Yalova',
  'Yozgat',
  'Zonguldak'
]

const yillar = [
  '2025',
  '2024',
  '2023',
  '2022',
  '2021',
  '2020',
  '2019'
]

const siralar = [
  'artan',
  'azalan'
]

const kategoriler = [
  'rank',
  'puan'
]


const visiblePageNumbers = computed(() => {
  const totalPageCount = totalPages.value
  const maxButtons = 9
  const currentPage = page.value

  if (totalPageCount <= maxButtons) {
    return Array.from({ length: totalPageCount }, (_, i) => i + 1)
  }

  let start = currentPage - Math.floor(maxButtons / 2)
  let end = currentPage + Math.floor(maxButtons / 2)

  if (start < 1) {
    start = 1
    end = maxButtons
  } else if (end > totalPageCount) {
    end = totalPageCount
    start = totalPageCount - maxButtons + 1
  }

  return Array.from({ length: end - start + 1 }, (_, i) => start + i)
})

async function fetchData() {
  try {
    const payload = {
      page: page.value,
      limit: limit.value,
      bolum_adi: bolumFilter.value
        ? bolumFilter.value.split(',').map(s => s.trim())
        : [],
      univ_adi: univFilter.value
        ? univFilter.value.split(',').map(s => s.trim())
        : [],
      fakulte: fakulFilter.value
        ? fakulFilter.value.split(',').map(s => s.trim())
        : [],
      sehir: sehirFilter.value ? [sehirFilter.value] : [],
      yil: yilFilter.value ? [yilFilter.value] : [],
      kategori: kategoriFilter.value !== '' ? kategoriFilter.value : undefined,
      sirala: siraFilter.value !== '' ? siraFilter.value : undefined,
      alan: alanFilter.value,
      ucret: ucretFilter.value,
      kurum: kurumFilter.value,
      rank_min: minRank.value !== '' ? Number(minRank.value) : undefined,
      rank_max: maxRank.value !== '' ? Number(maxRank.value) : undefined,
      puan_min: minPuan.value !== '' ? Number(minPuan.value) : undefined,
      puan_max: maxPuan.value !== '' ? Number(maxPuan.value) : undefined,
    }

    console.log('Sending payload:', payload)

    const response = await fetch('http://localhost:8000/v1/deneme-2', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify(payload),
    })

    if (!response.ok) {
      const errorText = await response.text()
      throw new Error(`HTTP ${response.status}: ${errorText}`)
    }

    const data = await response.json()
    console.log('Fetched data:', data)

    programList.value = data.results || []
    total.value = data.total || 0
  } catch (error) {
    console.error('Fetch hatası:', error)
  }
}


onMounted(fetchData)

watch(limit, () => {
  page.value = 1
})

watch([page, limit], fetchData)

const totalPages = computed(() => Math.ceil(total.value / limit.value))
</script>


<template>

  <div>
    <h2>Üniversite Program Listesi</h2>

    <!-- Filter Inputs Container -->
    <div style="display: flex; flex-direction: column; gap: 16px;">

      <!-- Text Inputs Group -->
      <div class="filter-group" style="display: flex; justify-content: center; gap: 16px;">
        <label style="flex: 1; min-width: 150px;">
          Üniversite Adı:<br />
          <input v-model="univFilter" placeholder="örn: ODTÜ" />
        </label>

        <label style="flex: 1; min-width: 150px;">
          Bölüm Adı:<br />
          <input v-model="bolumFilter" placeholder="örn: Mühendislik" />
        </label>

        <label style="flex: 1; min-width: 150px;">
          Fakülte Adı:<br />
          <input v-model="fakulFilter" placeholder="örn: Tıp Fakültesi" />
        </label>
      </div>


      <!-- Dropdowns Group: same line, shared background -->
      <div class="filter-group filter-row">
        <label style="flex: 1; margin-right: 10px;">
          Şehir:
          <select v-model="sehirFilter">
            <option value="">Tümü</option>
            <option v-for="sehir in sehirler" :key="sehir" :value="sehir">{{ sehir }}</option>
          </select>
        </label>

        <label style="flex: 1;">
          Yıl:
          <select v-model="yilFilter">
            <option value="">Tümü</option>
            <option v-for="yil in yillar" :key="yil" :value="yil">{{ yil }}</option>
          </select>
        </label>
      </div>


      <!-- Checkbox group, horizontal with shared background -->
      <div class="filter-group filter-row checkbox-group">
        <label>
          <input type="checkbox" value="say" v-model="alanFilter" /> Say
        </label>
        <label>
          <input type="checkbox" value="ea" v-model="alanFilter" /> EA
        </label>
        <label>
          <input type="checkbox" value="soz" v-model="alanFilter" /> Söz
        </label>
        <label>
          <input type="checkbox" value="dil" v-model="alanFilter" /> Dil
        </label>
      </div>

      <!-- Checkbox group, horizontal with shared background -->
      <div class="filter-group filter-row checkbox-group">
        <label>
          <input type="checkbox" value="0" v-model="ucretFilter" /> Ücretsiz/Burslu
        </label>
        <label>
          <input type="checkbox" value="75" v-model="ucretFilter" /> %75 Burslu
        </label>
        <label>
          <input type="checkbox" value="50" v-model="ucretFilter" /> %50 Burslu
        </label>
        <label>
          <input type="checkbox" value="25" v-model="ucretFilter" /> %25 Burslu
        </label>
        <label>
          <input type="checkbox" value="100" v-model="ucretFilter" /> Ücretli
        </label>
      </div>


      <!-- Checkbox group, horizontal with shared background -->
      <div class="filter-group filter-row checkbox-group">
        <label>
          <input type="checkbox" value="devlet" v-model="kurumFilter" /> Devlet
        </label>
        <label>
          <input type="checkbox" value="vakıf" v-model="kurumFilter" /> Vakıf
        </label>
      </div>

      <!-- Rank Filter Group -->
      <div class="filter-group" style="display: flex; gap: 16px; justify-content: center;">
        <label style="flex: 1; min-width: 100px;">
          Min Rank:<br />
          <input type="number" v-model.number="minRank" placeholder="örn: 1000" />
        </label>

        <label style="flex: 1; min-width: 100px;">
          Max Rank:<br />
          <input type="number" v-model.number="maxRank" placeholder="örn: 100000" />
        </label>
      </div>

      <!-- Puan Filter Group -->
      <div class="filter-group" style="display: flex; gap: 16px; justify-content: center;">
        <label style="flex: 1; min-width: 100px;">
          Min Puan:<br />
          <input type="number" v-model.number="minPuan" placeholder="örn: 250" />
        </label>

        <label style="flex: 1; min-width: 100px;">
          Max Puan:<br />
          <input type="number" v-model.number="maxPuan" placeholder="örn: 500" />
        </label>
      </div>


      <!-- Dropdowns Group: same line, shared background -->
      <div class="filter-group filter-row">
        <label style="flex: 1; margin-right: 10px;">
          Sıralama Kategorisi:
          <select v-model="kategoriFilter">
            <option value="">Seçiniz</option>
            <option v-for="kategori in kategoriler" :key="kategori" :value="kategori">{{ kategori }}</option>
          </select>
        </label>

        <label style="flex: 1;">
          Sıralama Artışı:
          <select v-model="siraFilter">
            <option value="">Seçiniz</option>
            <option v-for="sirala in siralar" :key="sirala" :value="sirala">{{ sirala }}</option>
          </select>
        </label>
      </div>

      <!-- Filter button, own line -->
      <button @click="fetchData" style="align-self: start;">Filtrele</button>
    </div>

    <!-- Limit Selector -->
    <label>
      Sayfa Başına Kayıt:
      <select v-model="limit">
        <option :value="2">2</option>
        <option :value="5">5</option>
        <option :value="10">10</option>
        <option :value="20">20</option>
      </select>
    </label>

    <!-- Table -->
    <table>
      <thead>
        <tr>
          <th>Üniversite</th>
          <th>Bölüm</th>
          <th>Şehir</th>
          <th>Burs (%)</th>
          <th>Rank</th>
          <th>Puan</th>
          <th>Kurum</th>
          <th>Alan</th>
          <th>Fakülte</th>
          <th>Yıl</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="(item, index) in programList" :key="index">
          <td>{{ item.univ_adi }}</td>
          <td>{{ item.bolum_adi }}</td>
          <td>{{ item.sehir }}</td>
          <td>
            <span v-if="item.kurum === 'devlet'">-</span>
            <span v-else>{{ item.ucret }}</span>
          </td>
          <td>{{ item.rank }}</td>
          <td>{{ item.puan }}</td>
          <td>{{ item.kurum }}</td>
          <td>{{ item.alan }}</td>
          <td>{{ item.fakulte }}</td>
          <td>{{ item.yil }}</td>
        </tr>
      </tbody>
    </table>

    <!-- Pagination -->
    <div style="margin-top: 10px;">
      <button :disabled="page === 1" @click="page--">⟨ Önceki</button>

      <button
        v-for="n in visiblePageNumbers"
        :key="n"
        @click="page = n"
        :class="{ active: page === n }"
        style="margin: 0 2px;"
      >
        {{ n }}
      </button>

      <button :disabled="page === totalPages" @click="page++">Sonraki ⟩</button>
    </div>


  </div>
</template>


<style scoped>
h2 {
  font-family: Arial, sans-serif;
  padding: 20px 0 0 0;
}

table {
  border-collapse: collapse;
  width: 100%;
  margin-top: 20px;
  font-family: Arial, sans-serif;
}

th,
td {
  border: 1px solid #ccc;
  padding: 8px;
  text-align: left;
}

th {
  background-color: #6c5681ff;
}


.filter-row label {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.filter-group {
  background-color: #6c5681ff;
  padding: 12px 16px;
  border-radius: 8px;
  box-shadow: 0 1px 4px rgb(0 0 0 / 0.1);
}

.filter-row {
  display: flex;
  gap: 16px;
  align-items: center;
}

.checkbox-group {
  display: flex;
  justify-content: center; 
  align-items: center; 
  gap: 20px;
}

.checkbox-group label {
  font-weight: 500;
  cursor: pointer;
  user-select: none;
  display: flex;
  align-items: center; 
}

.checkbox-group input[type="checkbox"] {
  margin-right: 6px;
  cursor: pointer;
}




</style>