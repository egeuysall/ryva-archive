DROP TRIGGER IF EXISTS on_auth_user_created ON auth.users;
DROP FUNCTION IF EXISTS public.handle_new_user();
DROP TRIGGER IF EXISTS update_users_updated_at ON public.users;
DROP FUNCTION IF EXISTS public.update_updated_at_column();
DROP INDEX IF EXISTS public.idx_users_email;
DROP TABLE IF EXISTS public.users CASCADE;
