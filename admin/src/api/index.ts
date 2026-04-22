import { http } from '../lib/http'
import type {
  Article,
  Brand,
  Category,
  Characteristic,
  DashboardHealth,
  Feedback,
  Image,
  LoginPayload,
  LoginResponse,
  AdminOrderDetail,
  Order,
  Product,
  ProductCharacteristic,
  Review,
  User,
} from '../types/api'

export const api = {
  login(payload: LoginPayload) {
    return http.post<LoginResponse>('/login', payload)
  },
  refresh(refreshToken: string) {
    return http.post<LoginResponse>('/refresh', { refresh_token: refreshToken })
  },
  getDashboardHealth() {
    return http.get<DashboardHealth>('/admin/dashboard/health')
  },
  getProducts() {
    return http.get<Product[]>('/products?limit=100&offset=0')
  },
  getProduct(id: number) {
    return http.get<Product>(`/products/${id}`)
  },
  createProduct(payload: Omit<Product, 'id' | 'created_at' | 'updated_at'>) {
    return http.post<Product>('/products', payload)
  },
  updateProduct(
    id: number,
    payload: Partial<Pick<Product, 'title' | 'description' | 'price' | 'stock' | 'category_id' | 'brand_id' | 'src_main_img'>>,
  ) {
    return http.put<Product>(`/products/${id}`, payload)
  },
  deleteProduct(id: number) {
    return http.delete(`/products/${id}`)
  },
  uploadProductImage(productId: number, file: File) {
    const formData = new FormData()
    formData.append('image', file)
    return http.post<{ src: string }>(`/product-images/${productId}`, formData, {
      headers: { 'Content-Type': 'multipart/form-data' },
    })
  },
  getProductImages(productId: number) {
    return http.get<Image[]>(`/product-images/${productId}`)
  },
  deleteProductImage(imageId: number) {
    return http.delete(`/product-images/item/${imageId}`)
  },
  getProductCharacteristics(productId: number) {
    return http.get<ProductCharacteristic[]>(`/products/${productId}/characteristics`)
  },
  replaceProductCharacteristics(productId: number, items: Array<{ characteristic_id: number; value: string }>) {
    return http.put(`/products/${productId}/characteristics`, { items })
  },
  getCategories() {
    return http.get<Category[]>('/categories')
  },
  createCategory(payload: { title: string; src_img?: string; main_category_id?: number }) {
    return http.post<Category>('/categories', payload)
  },
  updateCategory(id: number, payload: { title?: string; src_img?: string; main_category_id?: number }) {
    return http.put<Category>(`/categories/${id}`, payload)
  },
  deleteCategory(id: number) {
    return http.delete(`/categories/${id}`)
  },
  uploadCategoryImage(id: number, file: File) {
    const formData = new FormData()
    formData.append('image', file)
    return http.post<Category>(`/categories/${id}/image`, formData, {
      headers: { 'Content-Type': 'multipart/form-data' },
    })
  },
  getBrands() {
    return http.get<Brand[]>('/brands')
  },
  createBrand(payload: { title: string; src_img?: string }) {
    return http.post<Brand>('/brands', payload)
  },
  updateBrand(id: number, payload: { title?: string; src_img?: string }) {
    return http.put<Brand>(`/brands/${id}`, payload)
  },
  deleteBrand(id: number) {
    return http.delete(`/brands/${id}`)
  },
  uploadBrandImage(id: number, file: File) {
    const formData = new FormData()
    formData.append('image', file)
    return http.post<Brand>(`/brands/${id}/image`, formData, {
      headers: { 'Content-Type': 'multipart/form-data' },
    })
  },
  getCharacteristics() {
    return http.get<Characteristic[]>('/characteristics')
  },
  createCharacteristic(payload: { title: string }) {
    return http.post<Characteristic>('/characteristics', payload)
  },
  updateCharacteristic(id: number, payload: { title: string }) {
    return http.put<Characteristic>(`/characteristics/${id}`, payload)
  },
  deleteCharacteristic(id: number) {
    return http.delete(`/characteristics/${id}`)
  },
  getReviews() {
    return http.get<Review[]>('/admin/reviews')
  },
  setReviewStatus(id: number, isApproved: boolean) {
    return http.patch(`/admin/reviews/${id}/status`, { is_approved: isApproved })
  },
  getFeedbacks() {
    return http.get<Feedback[]>('/feedback')
  },
  setFeedbackStatus(id: number, isProcessed: boolean) {
    return http.patch(`/feedback/${id}/status`, { is_processed: isProcessed })
  },
  getOrders() {
    return http.get<Order[]>('/admin/orders')
  },
  getOrder(id: number) {
    return http.get<AdminOrderDetail>(`/admin/orders/${id}`)
  },
  setOrderStatus(id: number, status: string) {
    return http.patch<Order>(`/admin/orders/${id}/status`, { status })
  },
  getUsers() {
    return http.get<User[]>('/admin/users')
  },
  setUserRole(id: number, role: 'user' | 'admin') {
    return http.patch<User>(`/admin/users/${id}/role`, { role })
  },
  deleteUser(id: number) {
    return http.delete(`/admin/users/${id}`)
  },
  getAdminArticles() {
    return http.get<Article[]>('/admin/articles')
  },
  createArticle(payload: { title: string; body_html: string; published: boolean }) {
    return http.post<Article>('/admin/articles', payload)
  },
  updateArticle(id: number, payload: Partial<Pick<Article, 'title' | 'body_html' | 'published'>>) {
    return http.put<Article>(`/admin/articles/${id}`, payload)
  },
  deleteArticle(id: number) {
    return http.delete(`/admin/articles/${id}`)
  },
  setArticlePublished(id: number, published: boolean) {
    return http.patch<Article>(`/admin/articles/${id}/published`, { published })
  },
  uploadArticleImage(id: number, file: File) {
    const formData = new FormData()
    formData.append('image', file)
    return http.post<Article>(`/admin/articles/${id}/image`, formData, {
      headers: { 'Content-Type': 'multipart/form-data' },
    })
  },
}
