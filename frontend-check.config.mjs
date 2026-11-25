import react from '/home/oaa/web-frontend-availability/node_modules/@vitejs/plugin-react/dist/index.js';
export default { root:'/home/oaa/web-frontend-availability', plugins:[react()], server:{ host:true, port:3001, strictPort:true, proxy:{ '/api':{ target:'http://127.0.0.1:8082', changeOrigin:true }, '/media':{target:'http://127.0.0.1:9000',changeOrigin:true} } } };
