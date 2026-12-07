// rea decompile_all
// name: pxcloud-next/internal/tunnel::pxcloud-next/internal/tunnel.Run
// address: 0x71d820
// body: available
// range: 0x71d820-0x71e046 inclusive
// range: 0x71e065-0x71e929 inclusive
// range: 0x71e92b-0x71e959 inclusive
// non_contiguous: true
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Ghidra Listing reports a terminal call at 0x71e925 to 0x44a020 runtime::runtime.panicdivide (external=false, thunk=false, hasNoReturn=true); fallthrough is excluded by Ghidra's flow model. This records Ghidra's FunctionManager flag, not an independent verification that the callee cannot return.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* WARNING: Removing unreachable block (ram,0x0071dfa4) */
/* WARNING: Removing unreachable block (ram,0x0071ddbb) */
/* WARNING: Removing unreachable block (ram,0x0071dbc2) */
/* WARNING: Removing unreachable block (ram,0x0071d876) */
/* WARNING: Removing unreachable block (ram,0x0071da70) */
/* WARNING: Removing unreachable block (ram,0x0071dcbc) */
/* WARNING: Removing unreachable block (ram,0x0071de76) */
/* WARNING: Removing unreachable block (ram,0x0071e84f) */
/* WARNING: Removing unreachable block (ram,0x0071e208) */
/* Golang function info: {@address 00a64ad0 "Flags: []"}
   Golang source: pxcloud-next/internal/tunnel/session.go:590
   Golang stacktrace signature: [partial] func pxcloud-next/internal/tunnel.Run(struct? {8, ???})
   ??? */

error pxcloud-next/internal/tunnel::pxcloud_next_internal_tunnel_Run
                (context_Context_itab *param_1,unsafe_Pointer param_2)

{
  uint64 uVar1;
  chan_tunnel_packet prVar2;
  chan_tunnel_packet prVar3;
  chan_tunnel_packet prVar4;
  char *pcVar5;
  undefined8 uVar6;
  context_Context parent;
  undefined8 *puVar7;
  pxcloud_next_internal_tunnel_Config *ppVar8;
  pxcloud_next_internal_tunnel_Config *ppVar9;
  undefined8 *puVar10;
  os_File *extraout_RAX;
  struct___F_uintptr__X0__os_File__ *f;
  runtime_hchan *prVar11;
  int size;
  struct___F_uintptr__X0_chan_struct_____X1_context_CancelFunc__X2__tunnel_Config__X3__os_File__X4__atomic_Bool__X5__tunnel_Stats__X6__tunnel_inputQueue__X7__atomic_Uint64__
  *fn;
  struct___F_uintptr__X0_chan_struct_____X1_context_Context__X2__tunnel_Stats__X3__tunnel_Config__
  *fn_00;
  net_PacketConn_itab *extraout_RAX_00;
  struct___F_uintptr__X0_net_PacketConn__ *f_00;
  context_CancelFunc *_context;
  unsafe_Pointer pvVar12;
  runtime_itab *extraout_RAX_01;
  struct___F_uintptr__X0__tunnel_Stats__ *psVar13;
  runtime_itab *prVar14;
  unsafe_Pointer extraout_RCX;
  undefined8 extraout_RCX_00;
  undefined8 extraout_RCX_01;
  undefined8 *puVar15;
  int iVar16;
  sdword sVar17;
  error_itab *extraout_RBX;
  unsafe_Pointer extraout_RBX_00;
  int extraout_RBX_01;
  undefined8 *puVar18;
  runtime_itab *extraout_RSI;
  runtime_itab *extraout_RSI_00;
  runtime_itab *prVar19;
  int extraout_RDI;
  int extraout_RDI_00;
  uint uVar20;
  int iVar21;
  bool bVar22;
  internal_abi_Type *piVar23;
  unsafe_Pointer pvVar24;
  error eVar25;
  context_Context ctx;
  context_Context ctx_00;
  context_Context parent_00;
  undefined1 auVar26 [16];
  string val;
  any e;
  multireturn_context_Context_context_CancelFunc___ mVar27;
  multireturn_int_bool_ mVar28;
  interface___ iVar29;
  interface___ iVar30;
  interface___ iVar31;
  interface___ iVar32;
  interface___ iVar33;
  undefined8 uStack0000000000000008;
  context_Context_itab *pcStack00000000000000f0;
  unsafe_Pointer pvStack00000000000000f8;
  undefined8 auStackY_a10 [128];
  pxcloud_next_internal_tunnel_Config in_stack_fffffffffffff9f0;
  undefined1 auStack_526 [86];
  uint16 local_4d0 [4];
  net_PacketConn_itab *local_4c8;
  int local_4c0;
  int local_4b8;
  int local_4b0;
  context_Context_itab *local_4a8;
  runtime__defer local_4a0;
  runtime__defer local_470;
  runtime__defer local_440;
  runtime__defer local_410;
  runtime__defer local_3e0;
  runtime__defer local_3b0;
  runtime_hchan *local_380;
  error local_378;
  os_File *local_368;
  time_Timer *local_360;
  func___bool *local_358;
  runtime_hchan *local_350;
  pxcloud_next_internal_tunnel_Stats *local_348;
  runtime_hchan *local_340;
  pxcloud_next_internal_tunnel_inputQueue *local_338;
  undefined8 local_330;
  unsafe_Pointer local_328;
  context_CancelFunc *local_320;
  runtime_itab *local_318;
  context_CancelFunc *local_310;
  context_CancelFunc *local_308;
  undefined8 local_300 [14];
  int local_290;
  int local_248;
  undefined8 local_218 [24];
  char local_158;
  func__ local_130;
  context_CancelFunc *local_128;
  runtime_hchan *local_120;
  func__ local_118;
  context_CancelFunc *local_110;
  os_File *local_108;
  runtime_hchan *local_100;
  func__ local_f8;
  pxcloud_next_internal_tunnel_Stats *local_f0;
  pxcloud_next_internal_tunnel_Config *local_e8;
  func__ local_e0;
  func___bool *local_d8;
  func__ local_d0;
  os_File *local_c8;
  code *local_c0;
  undefined *local_b8;
  undefined8 local_b0;
  internal_abi_Type **local_a8;
  undefined8 local_a0;
  undefined8 local_98;
  sync_atomic_Value *local_90;
  runtime_itab *local_88;
  sync_atomic_Value *local_80;
  sync_atomic_Uint64 *local_78;
  unsafe_Pointer local_68;
  runtime_scase local_60;
  <_chan_struct___ local_50;
  unsafe_Pointer pvStack_48;
  internal_abi_Type *local_40;
  runtime_itab *prStack_38;
  internal_abi_Type *local_30;
  unsafe_Pointer pvStack_28;
  internal_abi_Type *local_20;
  unsafe_Pointer pvStack_18;
  pxcloud_next_internal_tunnel_Config *local_10;
  
  piVar23 = (internal_abi_Type *)0x0;
  pvVar24 = (unsafe_Pointer)0x0;
  pcStack00000000000000f0 = param_1;
  pvStack00000000000000f8 = param_2;
  while (auStack_526 + -0x6a <= CURRENT_G.stackguard0) {
    runtime::runtime_morestack_noctxt();
  }
  local_378.data = pvVar24;
  local_378.tab = (error_itab *)piVar23;
  local_10 = runtime::runtime_newobject(&pxcloud_next_internal_tunnel_Config___Struct_type.Type);
  sVar17 = 3;
  ppVar8 = local_10;
  puVar7 = &uStack0000000000000008;
  do {
    puVar10 = puVar7;
    ppVar9 = ppVar8;
    iVar16 = puVar10[1];
    (ppVar9->Role).str = (char *)*puVar10;
    (ppVar9->Role).len = iVar16;
    iVar16 = puVar10[3];
    (ppVar9->Listen).str = (char *)puVar10[2];
    (ppVar9->Listen).len = iVar16;
    iVar16 = puVar10[5];
    (ppVar9->Peer).str = (char *)puVar10[4];
    (ppVar9->Peer).len = iVar16;
    iVar16 = puVar10[7];
    (ppVar9->Carrier).str = (char *)puVar10[6];
    (ppVar9->Carrier).len = iVar16;
    sVar17 = sVar17 + -1;
    ppVar8 = (pxcloud_next_internal_tunnel_Config *)&ppVar9->Profile;
    puVar7 = puVar10 + 8;
  } while (sVar17 != 0);
  iVar16 = puVar10[9];
  (ppVar9->Profile).str = (char *)puVar10[8];
  (ppVar9->Profile).len = iVar16;
  iVar16 = puVar10[0xb];
  (ppVar9->Tun).str = (char *)puVar10[10];
  (ppVar9->Tun).len = iVar16;
  pcVar5 = (char *)puVar10[0xc];
  (ppVar9->Tun).len = puVar10[0xb];
  (ppVar9->Address).str = pcVar5;
  sVar17 = 3;
  puVar7 = auStackY_a10 + 0x80;
  ppVar8 = local_10;
  do {
    ppVar9 = ppVar8;
    puVar10 = puVar7;
    iVar16 = (ppVar9->Role).len;
    *puVar10 = (ppVar9->Role).str;
    puVar10[1] = iVar16;
    iVar16 = (ppVar9->Listen).len;
    puVar10[2] = (ppVar9->Listen).str;
    puVar10[3] = iVar16;
    iVar16 = (ppVar9->Peer).len;
    puVar10[4] = (ppVar9->Peer).str;
    puVar10[5] = iVar16;
    iVar16 = (ppVar9->Carrier).len;
    puVar10[6] = (ppVar9->Carrier).str;
    puVar10[7] = iVar16;
    sVar17 = sVar17 + -1;
    puVar7 = puVar10 + 8;
    ppVar8 = (pxcloud_next_internal_tunnel_Config *)&ppVar9->Profile;
  } while (sVar17 != 0);
  iVar16 = (ppVar9->Profile).len;
  puVar10[8] = (ppVar9->Profile).str;
  puVar10[9] = iVar16;
  iVar16 = (ppVar9->Tun).len;
  puVar10[10] = (ppVar9->Tun).str;
  puVar10[0xb] = iVar16;
  pcVar5 = (ppVar9->Address).str;
  puVar10[0xb] = (ppVar9->Tun).len;
  puVar10[0xc] = pcVar5;
  eVar25 = pxcloud_next_internal_tunnel_Config_Validate(in_stack_fffffffffffff9f0);
  if (eVar25.tab != (error_itab *)0x0) {
    local_378 = eVar25;
    runtime::runtime_deferreturn();
    return local_378;
  }
  sVar17 = 3;
  puVar7 = auStackY_a10 + 0x80;
  ppVar8 = local_10;
  do {
    ppVar9 = ppVar8;
    puVar10 = puVar7;
    iVar16 = (ppVar9->Role).len;
    *puVar10 = (ppVar9->Role).str;
    puVar10[1] = iVar16;
    iVar16 = (ppVar9->Listen).len;
    puVar10[2] = (ppVar9->Listen).str;
    puVar10[3] = iVar16;
    iVar16 = (ppVar9->Peer).len;
    puVar10[4] = (ppVar9->Peer).str;
    puVar10[5] = iVar16;
    iVar16 = (ppVar9->Carrier).len;
    puVar10[6] = (ppVar9->Carrier).str;
    puVar10[7] = iVar16;
    sVar17 = sVar17 + -1;
    puVar7 = puVar10 + 8;
    ppVar8 = (pxcloud_next_internal_tunnel_Config *)&ppVar9->Profile;
  } while (sVar17 != 0);
  iVar16 = (ppVar9->Profile).len;
  puVar10[8] = (ppVar9->Profile).str;
  puVar10[9] = iVar16;
  iVar16 = (ppVar9->Tun).len;
  puVar10[10] = (ppVar9->Tun).str;
  puVar10[0xb] = iVar16;
  pcVar5 = (ppVar9->Address).str;
  puVar10[0xb] = (ppVar9->Tun).len;
  puVar10[0xc] = pcVar5;
  pxcloud_next_internal_tunnel_OpenTUN();
  if (extraout_RBX != (error_itab *)0x0) {
    local_378.data = extraout_RCX;
    local_378.tab = extraout_RBX;
    runtime::runtime_deferreturn();
    return local_378;
  }
  local_d0.F = pxcloud_next_internal_tunnel_Run_deferwrap1;
  local_3b0.fn = &local_d0;
  local_368 = extraout_RAX;
  local_c8 = extraout_RAX;
  runtime::runtime_deferprocStack(&local_3b0);
  parent.data = pvStack00000000000000f8;
  parent.tab = pcStack00000000000000f0;
  mVar27 = context::context_WithCancel(parent);
  local_3e0.fn = (func__ *)mVar27.~r1;
  local_68 = mVar27.~r0.data;
  local_4a8 = mVar27.~r0.tab;
  local_308 = (context_CancelFunc *)local_3e0.fn;
  runtime::runtime_deferprocStack(&local_3e0);
  f = runtime::runtime_newobject(&struct___F_uintptr__X0__os_File_____Struct_type.Type);
  f->F = (uintptr)pxcloud_next_internal_tunnel_Run_func1;
  f->X0 = local_368;
  ctx.data = local_68;
  ctx.tab = local_4a8;
  local_d8 = context::context_AfterFunc(ctx,(func__ *)f);
  local_e0.F = pxcloud_next_internal_tunnel_Run_deferwrap2;
  local_410.fn = &local_e0;
  runtime::runtime_deferprocStack(&local_410);
  local_348 = (pxcloud_next_internal_tunnel_Stats *)pxcloud_next_internal_tunnel_NewStats();
  local_f8.F = pxcloud_next_internal_tunnel_Run_func2;
  local_e8 = local_10;
  local_440.fn = &local_f8;
  local_f0 = local_348;
  runtime::runtime_deferprocStack(&local_440);
  sVar17 = 3;
  puVar7 = local_218;
  ppVar8 = local_10;
  do {
    ppVar9 = ppVar8;
    puVar10 = puVar7;
    iVar16 = (ppVar9->Role).len;
    *puVar10 = (ppVar9->Role).str;
    puVar10[1] = iVar16;
    iVar16 = (ppVar9->Listen).len;
    puVar10[2] = (ppVar9->Listen).str;
    puVar10[3] = iVar16;
    iVar16 = (ppVar9->Peer).len;
    puVar10[4] = (ppVar9->Peer).str;
    puVar10[5] = iVar16;
    iVar16 = (ppVar9->Carrier).len;
    puVar10[6] = (ppVar9->Carrier).str;
    puVar10[7] = iVar16;
    sVar17 = sVar17 + -1;
    puVar7 = puVar10 + 8;
    ppVar8 = (pxcloud_next_internal_tunnel_Config *)&ppVar9->Profile;
  } while (sVar17 != 0);
  iVar16 = (ppVar9->Profile).len;
  puVar10[8] = (ppVar9->Profile).str;
  puVar10[9] = iVar16;
  iVar16 = (ppVar9->Tun).len;
  puVar10[10] = (ppVar9->Tun).str;
  puVar10[0xb] = iVar16;
  pcVar5 = (ppVar9->Address).str;
  puVar10[0xb] = (ppVar9->Tun).len;
  puVar10[0xc] = pcVar5;
  local_380 = runtime::runtime_makechan(&chan_tunnel_packet___Chan_type,0x100);
  local_338 = runtime::runtime_newobject
                        (&pxcloud_next_internal_tunnel_inputQueue___Struct_type.Type);
  local_338->regular = local_380;
  sVar17 = 3;
  puVar7 = local_218;
  ppVar8 = &local_338->config;
  do {
    ppVar9 = ppVar8;
    puVar10 = puVar7;
    iVar16 = puVar10[1];
    (ppVar9->Role).str = (char *)*puVar10;
    (ppVar9->Role).len = iVar16;
    iVar16 = puVar10[3];
    (ppVar9->Listen).str = (char *)puVar10[2];
    (ppVar9->Listen).len = iVar16;
    iVar16 = puVar10[5];
    (ppVar9->Peer).str = (char *)puVar10[4];
    (ppVar9->Peer).len = iVar16;
    iVar16 = puVar10[7];
    (ppVar9->Carrier).str = (char *)puVar10[6];
    (ppVar9->Carrier).len = iVar16;
    sVar17 = sVar17 + -1;
    puVar7 = puVar10 + 8;
    ppVar8 = (pxcloud_next_internal_tunnel_Config *)&ppVar9->Profile;
  } while (sVar17 != 0);
  iVar16 = puVar10[9];
  (ppVar9->Profile).str = (char *)puVar10[8];
  (ppVar9->Profile).len = iVar16;
  iVar16 = puVar10[0xb];
  (ppVar9->Tun).str = (char *)puVar10[10];
  (ppVar9->Tun).len = iVar16;
  pcVar5 = (char *)puVar10[0xc];
  (ppVar9->Tun).len = puVar10[0xb];
  (ppVar9->Address).str = pcVar5;
  local_338->stats = local_348;
  if (local_158 != '\0') {
    prVar11 = runtime::runtime_makechan(&chan_tunnel_packet___Chan_type,0x40);
    local_338->direct = prVar11;
    sVar17 = 3;
    puVar7 = local_300;
    puVar10 = local_218;
    do {
      puVar18 = puVar10;
      puVar15 = puVar7;
      uVar6 = puVar18[1];
      *puVar15 = *puVar18;
      puVar15[1] = uVar6;
      uVar6 = puVar18[3];
      puVar15[2] = puVar18[2];
      puVar15[3] = uVar6;
      uVar6 = puVar18[5];
      puVar15[4] = puVar18[4];
      puVar15[5] = uVar6;
      uVar6 = puVar18[7];
      puVar15[6] = puVar18[6];
      puVar15[7] = uVar6;
      sVar17 = sVar17 + -1;
      puVar7 = puVar15 + 8;
      puVar10 = puVar18 + 8;
    } while (sVar17 != 0);
    uVar6 = puVar18[9];
    puVar15[8] = puVar18[8];
    puVar15[9] = uVar6;
    uVar6 = puVar18[0xb];
    puVar15[10] = puVar18[10];
    puVar15[0xb] = uVar6;
    uVar6 = puVar18[0xc];
    puVar15[0xb] = puVar18[0xb];
    puVar15[0xc] = uVar6;
    iVar16 = (local_290 + 0x51) * 8000;
    if (iVar16 == 0) {
                    /* WARNING: Subroutine does not return */
      runtime::runtime_panicdivide();
    }
    if (iVar16 == -1) {
      size = local_248 * -100000000;
    }
    else {
      size = (local_248 * 100000000) / iVar16;
    }
    if (size < 1) {
      size = 1;
    }
    else if (0x1000 < size) {
      size = 0x1000;
    }
    prVar11 = runtime::runtime_makechan(&chan_tunnel_packet___Chan_type,size);
    local_338->bulk = prVar11;
  }
  local_340 = runtime::runtime_makechan(&chan_struct______Chan_type,0);
  local_78 = runtime::runtime_mallocgc(0x10,(runtime__type *)0x0,true);
  local_78->v = 0;
  *(undefined4 *)&local_78[1].v = 0;
  fn = runtime::runtime_newobject
                 (&struct___F_uintptr__X0_chan_struct_____X1_context_CancelFunc__X2__tunnel_Config__X3__os_File__X4__atomic_Bool__X5__tunnel_Stats__X6__tunnel_inputQueue__X7__atomic_Uint64_____Struct_type
                   .Type);
  fn->F = (uintptr)pxcloud_next_internal_tunnel_Run_func3;
  fn->X0 = local_340;
  fn->X1 = local_308;
  fn->X2 = local_10;
  fn->X3 = local_368;
  fn->X4 = (sync_atomic_Bool *)(local_78 + 1);
  fn->X5 = local_348;
  fn->X6 = local_338;
  fn->X7 = local_78;
  runtime::runtime_newproc((runtime_funcval *)fn);
  local_118.F = pxcloud_next_internal_tunnel_Run_func4;
  local_110 = local_308;
  local_108 = local_368;
  local_100 = local_340;
  local_470.fn = &local_118;
  runtime::runtime_deferprocStack(&local_470);
  local_350 = runtime::runtime_makechan(&chan_struct______Chan_type,0);
  fn_00 = runtime::runtime_newobject
                    (&struct___F_uintptr__X0_chan_struct_____X1_context_Context__X2__tunnel_Stats__X3__tunnel_Config_____Struct_type
                      .Type);
  fn_00->F = (uintptr)pxcloud_next_internal_tunnel_Run_func5;
  fn_00->X0 = local_350;
  (fn_00->X1).tab = local_4a8;
  (fn_00->X1).data = local_68;
  fn_00->X2 = local_348;
  fn_00->X3 = local_10;
  runtime::runtime_newproc((runtime_funcval *)fn_00);
  local_130.F = pxcloud_next_internal_tunnel_Run_func6;
  local_128 = local_308;
  local_120 = local_350;
  local_4a0.fn = &local_130;
  runtime::runtime_deferprocStack(&local_4a0);
  do {
    eVar25 = (*local_4a8->Err)(local_68);
    if (eVar25.tab != (error_itab *)0x0) {
      local_378.data = pvVar24;
      local_378.tab = (error_itab *)piVar23;
      runtime::runtime_deferreturn();
      return local_378;
    }
    local_80 = &local_348->Phase;
    iVar29.data = &gostr_connecting;
    iVar29.tab = (interface____itab *)&string___String_type;
    sync/atomic::sync_atomic___Value__Store(local_80,iVar29);
    sVar17 = 3;
    puVar7 = auStackY_a10 + 0x80;
    ppVar8 = local_10;
    do {
      ppVar9 = ppVar8;
      puVar10 = puVar7;
      iVar16 = (ppVar9->Role).len;
      *puVar10 = (ppVar9->Role).str;
      puVar10[1] = iVar16;
      iVar16 = (ppVar9->Listen).len;
      puVar10[2] = (ppVar9->Listen).str;
      puVar10[3] = iVar16;
      iVar16 = (ppVar9->Peer).len;
      puVar10[4] = (ppVar9->Peer).str;
      puVar10[5] = iVar16;
      iVar16 = (ppVar9->Carrier).len;
      puVar10[6] = (ppVar9->Carrier).str;
      puVar10[7] = iVar16;
      sVar17 = sVar17 + -1;
      puVar7 = puVar10 + 8;
      ppVar8 = (pxcloud_next_internal_tunnel_Config *)&ppVar9->Profile;
    } while (sVar17 != 0);
    iVar16 = (ppVar9->Profile).len;
    puVar10[8] = (ppVar9->Profile).str;
    puVar10[9] = iVar16;
    iVar16 = (ppVar9->Tun).len;
    puVar10[10] = (ppVar9->Tun).str;
    puVar10[0xb] = iVar16;
    pcVar5 = (ppVar9->Address).str;
    puVar10[0xb] = (ppVar9->Tun).len;
    puVar10[0xc] = pcVar5;
    pxcloud_next_internal_tunnel_Config_OpenCarrier(in_stack_fffffffffffff9f0);
    bVar22 = extraout_RDI == 0;
    prVar19 = extraout_RSI;
    iVar16 = extraout_RDI;
    local_4c8 = extraout_RAX_00;
    local_330 = extraout_RCX_00;
    local_328 = extraout_RBX_00;
    if (!bVar22) goto LAB_0071e1cd;
    local_4b8 = extraout_RDI;
    local_318 = extraout_RSI;
    if (extraout_RAX_00 == (net_PacketConn_itab *)0x0) {
      prVar14 = (runtime_itab *)0x0;
    }
    else {
      uVar20 = (uint)extraout_RAX_00->Hash;
      do {
        iVar21 = (uVar20 & *(uint *)PTR_DAT_00b27ad0) * 0x10;
        if (*(runtime__type **)(PTR_DAT_00b27ad0 + iVar21 + 8) == extraout_RAX_00->Type) {
          prVar14 = *(runtime_itab **)(PTR_DAT_00b27ad0 + iVar21 + 0x10);
          goto LAB_0071e811;
        }
        uVar20 = uVar20 + 1;
      } while (*(runtime__type **)(PTR_DAT_00b27ad0 + iVar21 + 8) != (runtime__type *)0x0);
      prVar14 = runtime::runtime_typeAssert
                          ((internal_abi_TypeAssert *)&PTR_DAT_00b27ad0,extraout_RAX_00->Type);
      prVar19 = local_318;
      iVar16 = local_4b8;
    }
LAB_0071e811:
    while( true ) {
      if (prVar14 != (runtime_itab *)0x0) {
        local_88 = prVar14;
        psVar13 = runtime::runtime_newobject
                            (&struct___F_uintptr__X0__tunnel_Stats_____Struct_type.Type);
        psVar13->F = (uintptr)pxcloud_next_internal_tunnel_Run_func7;
        psVar13->X0 = local_348;
        (*(code *)local_88->Fun[0])(local_328,psVar13);
        prVar19 = local_318;
        iVar16 = local_4b8;
      }
      bVar22 = iVar16 == 0;
LAB_0071e1cd:
      if (bVar22) {
        f_00 = runtime::runtime_newobject
                         (&struct___F_uintptr__X0_net_PacketConn_____Struct_type.Type);
        f_00->F = (uintptr)pxcloud_next_internal_tunnel_Run_func8;
        (f_00->X0).tab = local_4c8;
        (f_00->X0).data = local_328;
        ctx_00.data = local_68;
        ctx_00.tab = local_4a8;
        local_358 = context::context_AfterFunc(ctx_00,(func__ *)f_00);
        parent_00.data = local_68;
        parent_00.tab = local_4a8;
        mVar27 = context::context_WithTimeout(parent_00,12000000000);
        local_320 = mVar27.~r1;
        sVar17 = 3;
        puVar7 = auStackY_a10 + 0x80;
        ppVar8 = local_10;
        do {
          ppVar9 = ppVar8;
          puVar10 = puVar7;
          iVar16 = (ppVar9->Role).len;
          *puVar10 = (ppVar9->Role).str;
          puVar10[1] = iVar16;
          iVar16 = (ppVar9->Listen).len;
          puVar10[2] = (ppVar9->Listen).str;
          puVar10[3] = iVar16;
          iVar16 = (ppVar9->Peer).len;
          puVar10[4] = (ppVar9->Peer).str;
          puVar10[5] = iVar16;
          iVar16 = (ppVar9->Carrier).len;
          puVar10[6] = (ppVar9->Carrier).str;
          puVar10[7] = iVar16;
          sVar17 = sVar17 + -1;
          puVar7 = puVar10 + 8;
          ppVar8 = (pxcloud_next_internal_tunnel_Config *)&ppVar9->Profile;
        } while (sVar17 != 0);
        iVar16 = (ppVar9->Profile).len;
        puVar10[8] = (ppVar9->Profile).str;
        puVar10[9] = iVar16;
        iVar16 = (ppVar9->Tun).len;
        puVar10[10] = (ppVar9->Tun).str;
        puVar10[0xb] = iVar16;
        pcVar5 = (ppVar9->Address).str;
        puVar10[0xb] = (ppVar9->Tun).len;
        puVar10[0xc] = pcVar5;
        pxcloud_next_internal_tunnel_Handshake
                  (mVar27.~r0.tab,mVar27.~r0.data,local_4c8,local_328,
                   &net::_net_UDPAddr__implements__net_Addr__itab,local_330);
        local_4b0 = extraout_RBX_01;
        local_310 = _context;
        local_88 = (runtime_itab *)extraout_RCX_01;
        (*local_320->F)(_context);
        auVar26._8_8_ = local_88;
        auVar26._0_8_ = local_4b0;
        if (local_4b0 == 0) {
          local_90 = &local_348->LastError;
          LOCK();
          uVar1 = local_78->v;
          local_78->v = local_78->v + 1;
          UNLOCK();
          local_4c0 = uVar1 + 1;
          LOCK();
          *(undefined4 *)&local_78[1].v = 1;
          UNLOCK();
          iVar30.data = &gostr_connected;
          iVar30.tab = (interface____itab *)&string___String_type;
          sync/atomic::sync_atomic___Value__Store(local_80,iVar30);
          iVar31.data = &DAT_0083b210;
          iVar31.tab = (interface____itab *)&string___String_type;
          sync/atomic::sync_atomic___Value__Store(local_90,iVar31);
          LOCK();
          (local_348->Connections).v = (local_348->Connections).v + 1;
          UNLOCK();
          local_30 = piVar23;
          pvStack_28 = pvVar24;
          local_20 = piVar23;
          pvStack_18 = pvVar24;
          pvStack_28 = runtime::runtime_convTstring(local_10->Carrier);
          local_30 = &string___String_type;
          pvStack_18 = runtime::runtime_convTstring(local_10->Profile);
          local_20 = &string___String_type;
          local_c0 = pxcloud_next_internal_tunnel_Run_Printf_func9;
          local_b0 = 0x2c;
          local_b8 = &DAT_0082fec0;
          local_a0 = 2;
          local_98 = 2;
          local_a8 = &local_30;
          log::log___Logger__output(DAT_00b33da0);
          prVar2 = local_338->regular;
          prVar3 = local_338->direct;
          prVar4 = local_338->bulk;
          sVar17 = 3;
          puVar7 = auStackY_a10 + 0x80;
          ppVar8 = local_10;
          do {
            ppVar9 = ppVar8;
            puVar10 = puVar7;
            iVar16 = (ppVar9->Role).len;
            *puVar10 = (ppVar9->Role).str;
            puVar10[1] = iVar16;
            iVar16 = (ppVar9->Listen).len;
            puVar10[2] = (ppVar9->Listen).str;
            puVar10[3] = iVar16;
            iVar16 = (ppVar9->Peer).len;
            puVar10[4] = (ppVar9->Peer).str;
            puVar10[5] = iVar16;
            iVar16 = (ppVar9->Carrier).len;
            puVar10[6] = (ppVar9->Carrier).str;
            puVar10[7] = iVar16;
            sVar17 = sVar17 + -1;
            puVar7 = puVar10 + 8;
            ppVar8 = (pxcloud_next_internal_tunnel_Config *)&ppVar9->Profile;
          } while (sVar17 != 0);
          iVar16 = (ppVar9->Profile).len;
          puVar10[8] = (ppVar9->Profile).str;
          puVar10[9] = iVar16;
          iVar16 = (ppVar9->Tun).len;
          puVar10[10] = (ppVar9->Tun).str;
          puVar10[0xb] = iVar16;
          pcVar5 = (ppVar9->Address).str;
          puVar10[0xb] = (ppVar9->Tun).len;
          puVar10[0xc] = pcVar5;
          auVar26 = pxcloud_next_internal_tunnel_runSessionWithIngress
                              (local_4a8,local_68,
                               &github.com/pion/dtls/v3::_dtls_Conn__implements__net_Conn__itab,
                               local_310,&os::_os_File__implements__io_Writer__itab,local_368,prVar2
                               ,prVar3,prVar4);
          LOCK();
          *(undefined4 *)&local_78[1].v = 0;
          UNLOCK();
        }
        local_88 = auVar26._8_8_;
        local_4b0 = auVar26._0_8_;
        (*local_358->F)((func___bool *)local_358->F);
        (*local_4c8->Close)(local_328);
        prVar19 = local_88;
        iVar16 = local_4b0;
      }
      local_4b0 = iVar16;
      local_88 = prVar19;
      eVar25 = (*local_4a8->Err)(local_68);
      if (eVar25.tab != (error_itab *)0x0) {
        local_378.data = pvVar24;
        local_378.tab = (error_itab *)piVar23;
        runtime::runtime_deferreturn();
        return local_378;
      }
      local_90 = &local_348->LastError;
      val = (string)(**(code **)(local_4b0 + 0x18))(local_88,eVar25.data);
      pvVar12 = runtime::runtime_convTstring(val);
      iVar32.data = pvVar12;
      iVar32.tab = (interface____itab *)&string___String_type;
      sync/atomic::sync_atomic___Value__Store(local_90,iVar32);
      iVar33.data = &gostr_reconnecting;
      iVar33.tab = (interface____itab *)&string___String_type;
      sync/atomic::sync_atomic___Value__Store(local_80,iVar33);
      if (local_4b0 == 0) {
        local_40 = (internal_abi_Type *)0x0;
      }
      else {
        local_40 = *(internal_abi_Type **)(local_4b0 + 8);
      }
      prStack_38 = local_88;
      local_c0 = pxcloud_next_internal_tunnel_Run_Printf_func10;
      local_b0 = 0x11;
      local_b8 = &DAT_0082371b;
      local_a0 = 1;
      local_98 = 1;
      local_a8 = &local_40;
      log::log___Logger__output(DAT_00b33da0);
      local_360 = time::time_NewTimer(1000000000);
      local_50 = (*local_4a8->Done)(local_68);
      local_60.c = local_360->C;
      local_60.elem = pvVar24;
      pvStack_48 = pvVar24;
      mVar28 = runtime::runtime_selectgo(&local_60,local_4d0,(uintptr *)0x0,0,2,true);
      if (mVar28.~r0 == 0) break;
      if (local_360->initTimer != false) {
        time::time_stopTimer(local_360);
        local_378.data = pvVar24;
        local_378.tab = (error_itab *)piVar23;
        runtime::runtime_deferreturn();
        return local_378;
      }
      e.data = &gostr_time__Stop_called_on_uninitializ;
      e.tab = (interface____itab *)&string___String_type;
      runtime::runtime_gopanic(e);
      prVar14 = extraout_RAX_01;
      prVar19 = extraout_RSI_00;
      iVar16 = extraout_RDI_00;
    }
  } while( true );
}

