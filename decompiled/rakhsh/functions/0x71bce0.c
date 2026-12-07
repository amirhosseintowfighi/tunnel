// rea decompile_all
// name: pxcloud-next/internal/tunnel::pxcloud-next/internal/tunnel.runSessionWithIngress.func16
// address: 0x71bce0
// body: available
// range: 0x71bce0-0x71bf66 inclusive
// range: 0x71bf7f-0x71bf89 inclusive
// non_contiguous: true
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* Golang function info: {@address 00a64578 "Flags: []"}
   Golang source: pxcloud-next/internal/tunnel/session.go:457
   Golang stacktrace signature: func pxcloud-next/internal/tunnel.runSessionWithIngress.func16() ???
   Golang signature [params_missing, return_info_missing, closure]: func(.context, ???) ??? */

error pxcloud-next/internal/tunnel::pxcloud_next_internal_tunnel_runSessionWithIngress_func16
                (struct___F_uintptr__X0_context_Context__X1_chan_tunnel_packet__X2__tunnel_Stats__
                 *_context)

{
  int iVar1;
  uint uVar2;
  int iVar3;
  undefined8 uVar4;
  unsafe_Pointer pvVar5;
  __uint8 _Var6;
  time_Time tVar7;
  multireturn_int_bool_ mVar8;
  uint16 local_c8 [4];
  context_Context_itab *local_c0;
  error local_b8;
  time_Ticker *local_a8;
  pxcloud_next_internal_tunnel_Stats *local_a0;
  unsafe_Pointer local_98;
  chan_tunnel_packet local_90;
  uint8 *local_88;
  uint8 *local_80;
  undefined8 uStack_78;
  undefined8 local_70;
  uint64 uStack_68;
  int64 local_60;
  time_Location *ptStack_58;
  undefined8 local_50;
  unsafe_Pointer pvStack_48;
  runtime_scase local_40;
  <_chan_struct___ local_30;
  unsafe_Pointer pvStack_28;
  code *local_20;
  time_Ticker *local_18;
  code **local_10;
  
  uVar4 = 0;
  pvVar5 = (unsafe_Pointer)0x0;
  while (&local_a8 <= CURRENT_G.stackguard0) {
    runtime::runtime_morestack();
  }
  local_c0 = (_context->X0).tab;
  local_98 = (_context->X0).data;
  local_90 = _context->X1;
  local_a0 = _context->X2;
  local_b8.tab = (error_itab *)uVar4;
  local_b8.data = pvVar5;
  local_10 = (code **)uVar4;
  local_a8 = time::time_NewTicker(1000000000);
  local_20 = pxcloud_next_internal_tunnel_runSessionWithIngress_func16_deferwrap1;
  local_10 = &local_20;
  local_18 = local_a8;
  while( true ) {
    local_30 = (*local_c0->Done)(local_98);
    local_40.c = local_a8->C;
    local_40.elem = pvVar5;
    pvStack_28 = pvVar5;
    mVar8 = runtime::runtime_selectgo(&local_40,local_c8,(uintptr *)0x0,0,2,true);
    if (mVar8.~r0 != 0) break;
    _Var6 = runtime::runtime_makeslice(&uint8___Uint8_type,9,9);
    local_88 = _Var6.array;
    *local_88 = 3;
    tVar7 = time::time_Now();
    iVar3 = tVar7.ext;
    if ((int)tVar7.wall < 0) {
      iVar3 = ((tVar7.wall & 0x7fffffffffffffff) >> 0x1e) + 0xdd7b17f80;
    }
    iVar1 = (int)(sdword)((dword)tVar7.wall & 0x3fffffff);
    uVar2 = iVar1 + iVar3 * 1000000000 + 0xa1b203eb3d1a0000;
    *(uint *)(local_88 + 1) =
         uVar2 >> 0x38 | (uVar2 & 0xff000000000000) >> 0x28 | (uVar2 & 0xff0000000000) >> 0x18 |
         (uVar2 & 0xff00000000) >> 8 | (uVar2 & 0xff000000) << 8 | (uVar2 & 0xff0000) << 0x18 |
         (uVar2 & 0xff00) << 0x28 | iVar1 << 0x38;
    tVar7 = time::time_Now();
    ptStack_58 = tVar7.loc;
    local_60 = tVar7.ext;
    uStack_68 = tVar7.wall;
    local_80 = local_88;
    uStack_78 = 9;
    local_70 = 9;
    local_50 = uVar4;
    pvStack_48 = pvVar5;
    pxcloud_next_internal_tunnel_enqueue
              (local_90,local_88,9,9,uStack_68,local_60,ptStack_58,uVar4,(uint)pvVar5 & 0xff,
               local_a0,3);
  }
  local_b8 = (*local_c0->Err)(local_98);
  (**local_10)();
  return local_b8;
}

