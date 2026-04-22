export interface Category {
  id: number
  title: string
  slug: string
  src_img?: string
  main_category_id?: number | null
  created_at?: string
  updated_at?: string
}

export interface ProductCharacteristicRow {
  id: number
  characteristic_id: number
  title: string
  value: string
}

export interface ProductImageRow {
  id: number
  product_id: number
  src: string
  alt?: string
}

export interface Brand {
  id: number
  title: string
  src_img?: string
  created_at?: string
  updated_at?: string
}

export interface Product {
  id: number
  title: string
  description?: string
  article: string
  sku: string
  price: number
  category_id: number
  brand_id: number
  src_main_img?: string
  stock: number
  created_at?: string
  updated_at?: string
  characteristics?: ProductCharacteristicRow[]
}

export interface ArticleSummary {
  id: number
  title: string
  src_img?: string
  created_at: string
  updated_at: string
}

/** Полная статья (публичный GET /articles/:id). */
export interface Article extends ArticleSummary {
  body_html: string
  published?: boolean
}

export interface Review {
  id: number
  user_id: number
  full_name: string
  email?: string
  phone?: string
  description: string
  product_id?: number | null
  is_approved: boolean
  created_at: string
}

export interface LoginResponse {
  access_token: string
  refresh_token: string
}

export interface ApiErrorBody {
  error?: string
}

export interface CartItem {
  id: number
  user_id: number
  product_id: number
  quantity: number
}

export interface FavoriteRow {
  user_id: number
  product_id: number
}

export interface UserProfile {
  id: number
  email: string
  first_name?: string
  last_name?: string
  phone?: string
  role: string
  created_at?: string
  updated_at?: string
}

/** Заказ пользователя (список / детали). */
export interface CustomerOrder {
  id: number
  user_id: number
  status: string
  total_price: number
  address: string
  comment: string
  phone: string
  email: string
  created_at: string
  updated_at: string
}

export interface CustomerOrderLine {
  id: number
  order_id: number
  product_id: number
  title: string
  price: number
  quantity: number
  total_price: number
}
