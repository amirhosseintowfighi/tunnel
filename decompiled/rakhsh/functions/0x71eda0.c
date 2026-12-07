// rea decompile_all
// name: pxcloud-next/internal/tunnel::pxcloud-next/internal/tunnel.Run.func3
// address: 0x71eda0
// body: available
// range: 0x71eda0-0x71f0f7 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* Golang function info: {@address 00a64dc8 "Flags: []"}
   Golang source: pxcloud-next/internal/tunnel/session.go:609
   Golang stacktrace signature: func pxcloud-next/internal/tunnel.Run.func3() ???
   Golang signature [params_missing, return_info_missing, closure]: func(.context, ???) ??? */

void pxcloud-next/internal/tunnel::pxcloud_next_internal_tunnel_Run_func3
               (struct___F_uintptr__X0_chan_struct_____X1_context_CancelFunc__X2__tunnel_Config__X3__os_File__X4__atomic_Bool__X5__tunnel_Stats__X6__tunnel_inputQueue__X7__atomic_Uint64__
                *_context)

{
  sync_atomic_Uint64 *psVar1;
  uint newLen;
  int iVar2;
  int iVar3;
  undefined8 uVar4;
  undefined8 uVar5;
  multireturn_int_error_ mVar6;
  __uint8 _Var7;
  time_Time tVar8;
  __uint8 _Var9;
  undefined8 local_c8;
  undefined8 uStack_c0;
  undefined8 local_b8;
  undefined8 uStack_b0;
  os_File *local_a8;
  pxcloud_next_internal_tunnel_Stats *local_a0;
  pxcloud_next_internal_tunnel_inputQueue *local_98;
  uint8 *local_90;
  uint8 *local_88;
  uint8 *local_80;
  int iStack_78;
  int local_70;
  uint64 uStack_68;
  int64 local_60;
  time_Location *ptStack_58;
  uint64 local_50;
  undefined8 uStack_48;
  code *local_40;
  chan_struct___ local_38;
  sync_atomic_Uint64 *local_30;
  sync_atomic_Bool *local_28;
  pxcloud_next_internal_tunnel_Config *local_20;
  code **local_18;
  context_CancelFunc *pcStack_10;
  
  uVar4 = 0;
  uVar5 = 0;
  while (&local_b8 <= CURRENT_G.stackguard0) {
    runtime::runtime_morestack();
  }
  local_20 = _context->X2;
  local_38 = _context->X0;
  pcStack_10 = _context->X1;
  local_a0 = _context->X5;
  local_a8 = _context->X3;
  local_28 = _context->X4;
  local_98 = _context->X6;
  local_30 = _context->X7;
  local_40 = pxcloud_next_internal_tunnel_Run_func3_deferwrap1;
  local_18 = &local_40;
  _Var9.len = local_20->MTU + 1;
  if (_Var9.len < 0x21) {
    local_90 = (uint8 *)&local_c8;
    local_c8 = uVar4;
    uStack_c0 = uVar5;
    local_b8 = uVar4;
    uStack_b0 = uVar5;
  }
  else {
    _Var7 = runtime::runtime_makeslice(&uint8___Uint8_type,_Var9.len,_Var9.len);
    local_90 = _Var7.array;
  }
  while( true ) {
    while( true ) {
      while( true ) {
        _Var9.array = local_90;
        _Var9.cap = _Var9.len;
        mVar6 = os::os___File__Read(local_a8,_Var9);
        newLen = mVar6.~r0;
        if (mVar6.~r1.tab != (error_itab *)0x0) {
          (*pcStack_10->F)((context_CancelFunc *)pcStack_10->F);
          (**local_18)();
          return;
        }
        if (local_28->v != 0) break;
        LOCK();
        (local_a0->Drops).v = (local_a0->Drops).v + 1;
        UNLOCK();
        LOCK();
        (local_a0->diag).drops[0].v = (local_a0->diag).drops[0].v + 1;
        UNLOCK();
      }
      if ((int)newLen <= local_20->MTU) break;
      LOCK();
      (local_a0->Drops).v = (local_a0->Drops).v + 1;
      UNLOCK();
      LOCK();
      psVar1 = (local_a0->diag).drops + 1;
      psVar1->v = psVar1->v + 1;
      UNLOCK();
    }
    if (_Var9.len < newLen) break;
    if (newLen == 0) {
      local_88 = (uint8 *)0x0;
      iVar3 = 0;
      iVar2 = 0;
    }
    else {
      _Var7 = runtime::runtime_growslice((unsafe_Pointer)0x0,newLen,0,newLen,&uint8___Uint8_type);
      iVar2 = _Var7.cap;
      iVar3 = _Var7.len;
      local_88 = _Var7.array;
    }
    runtime::runtime_memmove(local_88,local_90,newLen);
    tVar8 = time::time_Now();
    ptStack_58 = tVar8.loc;
    local_60 = tVar8.ext;
    uStack_68 = tVar8.wall;
    local_50 = local_30->v;
    local_80 = local_88;
    iStack_78 = iVar3;
    local_70 = iVar2;
    uStack_48 = uVar5;
    pxcloud_next_internal_tunnel___inputQueue__put(local_98);
  }
  runtime::runtime_panicBounds();
  runtime::runtime_deferreturn();
  return;
}

