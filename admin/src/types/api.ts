export interface LoginPayload {
  email: string
  password: string
}

export interface LoginResponse {
  access_token: string
  refresh_token: string
}

export interface RefreshPayload {
  refresh_token: string
}

export interface ProductCharacteristicItem {
  id: number
  characteristic_id: number
  title: string
  value: string
}

export interface Product {
  id: number
  title: string
  description: string
  article: string
  sku: string
  price: number
  category_id: number
  brand_id: number
  src_main_img?: string
  stock: number
  created_at: string
  updated_at: string
  characteristics?: ProductCharacteristicItem[]
}

export interface Image {
  id: number
  product_id: number
  src: string
  alt?: string
}

export interface ProductCharacteristic {
  id: number
  product_id: number
  characteristic_id: number
  value: string
}

export interface Category {
  id: number
  title: string
  slug: string
  src_img?: string
  main_category_id?: number
  created_at: string
  updated_at: string
}

export interface Brand {
  id: number
  title: string
  src_img?: string
  created_at: string
  updated_at: string
}

export interface Article {
  id: number
  title: string
  body_html: string
  src_img?: string
  published: boolean
  created_at: string
  updated_at: string
}

export interface Characteristic {
  id: number
  title: string
}

export interface Review {
  id: number
  user_id: number
  full_name?: string
  email?: string
  phone?: string
  description: string
  product_id?: number
  is_approved: boolean
  created_at: string
}

export interface Feedback {
  id: number
  full_name: string
  email: string
  phone?: string
  message: string
  is_processed: boolean
  created_at: string
}

export interface Order {
  id: number
  user_id: number
  status: string
  total_price: number
  address: string
  comment?: string
  phone: string
  email: string
  created_at: string
  updated_at: string
}

export interface OrderItem {
  id: number
  order_id: number
  product_id: number
  title: string
  price: number
  quantity: number
  total_price: number
}

export interface AdminOrderDetail {
  order: Order
  items: OrderItem[]
}

export interface User {
  id: number
  email: string
  first_name?: string
  last_name?: string
  phone?: string
  role: 'user' | 'admin'
  created_at: string
  updated_at: string
}

export interface DashboardHealth {
  status: string
}
