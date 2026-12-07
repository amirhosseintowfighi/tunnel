// rea decompile_all
// name: main.loadConfig
// address: 0x6deec0
// body: available
// range: 0x6deec0-0x6df326 inclusive
// range: 0x6df33f-0x6df368 inclusive
// non_contiguous: true
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* WARNING: Variable defined which should be unmapped: ~r1_local */

void main_loadConfig(string path,main_GoConfig ~r0,error ~r1)

{
  int iVar1;
  uint8 *puVar2;
  __uint8 in;
  error ~r1_00;
  __uint8 ~r0_00;
  interface___ out;
  __encoding_json_internal_jsonopts_Options opts;
  error err;
  string *psVar3;
  int in_RAX;
  main_GoConfig *extraout_RAX;
  undefined8 extraout_RAX_00;
  undefined8 *extraout_RAX_01;
  undefined8 *extraout_RAX_02;
  undefined8 *puVar4;
  undefined8 *extraout_RAX_03;
  int extraout_RAX_04;
  undefined8 *extraout_RAX_05;
  undefined8 *extraout_RAX_06;
  string *psVar5;
  sdword sVar6;
  main_GoConfig *pmVar7;
  void *in_RBX;
  int extraout_RBX;
  int extraout_RBX_00;
  void *~r0_01;
  void *~r0_02;
  void *~r0_03;
  undefined8 *extraout_R11;
  int unaff_R14;
  uint8 *in_XMM15_Qa;
  int in_XMM15_Qb;
  string in_stack_ffffffffffffff68;
  internal_abi_ITab *in_stack_ffffffffffffff78;
  internal_abi_Type *in_stack_ffffffffffffff80;
  void *in_stack_ffffffffffffff88;
  error in_stack_ffffffffffffff90;
  int in_stack_ffffffffffffffa0;
  undefined7 uStack_58;
  error ~r1_local;
  code *local_38 [2];
  undefined **local_28;
  encoding_json_internal_jsonopts_Struct *local_20;
  main_GoConfig *local_18;
  code **local_10;
  
                    /* Unresolved local var: main.GoConfig * &c@[???]
                       Unresolved local var: os.File * f@[???]
                       Unresolved local var: error err@[???]
                       Unresolved local var: []uint8 data@[???] */
  while (&local_18 <= *(main_GoConfig ***)(unaff_R14 + 0x10)) {
    runtime_morestack_noctxt();
  }
  sVar6 = 6;
  psVar3 = &path;
  do {
    psVar5 = psVar3;
    psVar5->str = in_XMM15_Qa;
    psVar5->len = in_XMM15_Qb;
    psVar5[1].str = in_XMM15_Qa;
    psVar5[1].len = in_XMM15_Qb;
    psVar5[2].str = in_XMM15_Qa;
    psVar5[2].len = in_XMM15_Qb;
    psVar5[3].str = in_XMM15_Qa;
    psVar5[3].len = in_XMM15_Qb;
    sVar6 = sVar6 + -1;
    psVar3 = psVar5 + 4;
  } while (sVar6 != 0);
  psVar5[4].str = in_XMM15_Qa;
  psVar5[4].len = in_XMM15_Qb;
  psVar5[5].str = in_XMM15_Qa;
  psVar5[5].len = in_XMM15_Qb;
  psVar5[6].str = in_XMM15_Qa;
  psVar5[6].len = in_XMM15_Qb;
  runtime_newobject((internal_abi_Type *)&DAT_00ac71e0,in_RBX);
  ~r1_00.data = in_stack_ffffffffffffff80;
  ~r1_00.tab = in_stack_ffffffffffffff78;
  local_18 = extraout_RAX;
  os_OpenFile(in_stack_ffffffffffffff68,in_RAX,(io_fs_FileMode)in_RBX,(os_File *)0x0,~r1_00);
  if (extraout_RBX != 0) {
    runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,~r0_01);
    extraout_RAX_06[1] = 0x19;
    *extraout_RAX_06 = &DAT_00763484;
    sVar6 = 6;
    psVar3 = &path;
    do {
      pmVar7 = local_18;
      psVar5 = psVar3;
      iVar1 = (pmVar7->Role).len;
      psVar5->str = (pmVar7->Role).str;
      psVar5->len = iVar1;
      iVar1 = (pmVar7->Mode).len;
      psVar5[1].str = (pmVar7->Mode).str;
      psVar5[1].len = iVar1;
      iVar1 = (pmVar7->Token).len;
      psVar5[2].str = (pmVar7->Token).str;
      psVar5[2].len = iVar1;
      iVar1 = (pmVar7->Listen).Host.len;
      psVar5[3].str = (pmVar7->Listen).Host.str;
      psVar5[3].len = iVar1;
      local_18 = (main_GoConfig *)&(pmVar7->Listen).Port;
      sVar6 = sVar6 + -1;
      psVar3 = psVar5 + 4;
    } while (sVar6 != 0);
    puVar2 = (pmVar7->Target).Host.str;
    psVar5[4].str = *(uint8 **)local_18;
    psVar5[4].len = (int)puVar2;
    iVar1 = (pmVar7->Target).Port;
    psVar5[5].str = (uint8 *)(pmVar7->Target).Host.len;
    psVar5[5].len = iVar1;
    puVar2 = (pmVar7->Cert).str;
    psVar5[6].str = (uint8 *)pmVar7->PoolPort;
    psVar5[6].len = (int)puVar2;
    return;
  }
  local_38[0] = main_loadConfig_deferwrap1;
  local_10 = local_38;
  runtime_mallocgcSmallScanNoHeaderSC3(0x18,(internal_abi_Type *)&DAT_00aa1c18,true,~r0_01);
  *extraout_RAX_01 = &PTR_DAT_00ad1078;
  puVar4 = extraout_RAX_01;
  if (runtime_writeBarrier._0_4_ != 0) {
    runtime_gcWriteBarrier1();
    *extraout_R11 = extraout_RAX_00;
    puVar4 = extraout_RAX_02;
  }
  puVar4[1] = extraout_RAX_00;
  puVar4[2] = 0x10001;
  ~r0_00.len = (int)in_stack_ffffffffffffff80;
  ~r0_00.array = (uint8 *)in_stack_ffffffffffffff78;
  ~r0_00.cap = (int)in_stack_ffffffffffffff88;
  io_ReadAll((io_Reader)in_stack_ffffffffffffff68,~r0_00,in_stack_ffffffffffffff90);
  if ((~r0_02 != (void *)0x0) || (0x10000 < extraout_RBX_00)) {
    runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,~r0_02);
    extraout_RAX_03[1] = 0x1b;
    *extraout_RAX_03 = &DAT_00764559;
    sVar6 = 6;
    psVar3 = &path;
    do {
      pmVar7 = local_18;
      psVar5 = psVar3;
      iVar1 = (pmVar7->Role).len;
      psVar5->str = (pmVar7->Role).str;
      psVar5->len = iVar1;
      iVar1 = (pmVar7->Mode).len;
      psVar5[1].str = (pmVar7->Mode).str;
      psVar5[1].len = iVar1;
      iVar1 = (pmVar7->Token).len;
      psVar5[2].str = (pmVar7->Token).str;
      psVar5[2].len = iVar1;
      iVar1 = (pmVar7->Listen).Host.len;
      psVar5[3].str = (pmVar7->Listen).Host.str;
      psVar5[3].len = iVar1;
      local_18 = (main_GoConfig *)&(pmVar7->Listen).Port;
      sVar6 = sVar6 + -1;
      psVar3 = psVar5 + 4;
    } while (sVar6 != 0);
    puVar2 = (pmVar7->Target).Host.str;
    psVar5[4].str = *(uint8 **)local_18;
    psVar5[4].len = (int)puVar2;
    iVar1 = (pmVar7->Target).Port;
    psVar5[5].str = (uint8 *)(pmVar7->Target).Host.len;
    psVar5[5].len = iVar1;
    puVar2 = (pmVar7->Cert).str;
    psVar5[6].str = (uint8 *)pmVar7->PoolPort;
    psVar5[6].len = (int)puVar2;
    (**local_10)();
    return;
  }
  local_28 = &PTR_DAT_00ad1178;
  local_20 = &encoding_json_internal_jsonopts_DefaultOptionsV1;
  in.cap = (int)in_stack_ffffffffffffff78;
  in.array = in_stack_ffffffffffffff68.str;
  in.len = in_stack_ffffffffffffff68.len;
  out.data = in_stack_ffffffffffffff88;
  out._type = in_stack_ffffffffffffff80;
  opts.cap = in_stack_ffffffffffffffa0;
  opts.array = (encoding_json_internal_jsonopts_Options *)in_stack_ffffffffffffff90.tab;
  opts.len = (int)in_stack_ffffffffffffff90.data;
  err.tab._7_1_ = 1;
  err.tab._0_7_ = uStack_58;
  err.data = in_XMM15_Qa;
  encoding_json_v2_Unmarshal(in,out,opts,err);
  if (extraout_RAX_04 == 0) {
    main___GoConfig__validate(local_18,(error)in_stack_ffffffffffffff68);
    sVar6 = 6;
    psVar3 = &path;
    do {
      pmVar7 = local_18;
      psVar5 = psVar3;
      iVar1 = (pmVar7->Role).len;
      psVar5->str = (pmVar7->Role).str;
      psVar5->len = iVar1;
      iVar1 = (pmVar7->Mode).len;
      psVar5[1].str = (pmVar7->Mode).str;
      psVar5[1].len = iVar1;
      iVar1 = (pmVar7->Token).len;
      psVar5[2].str = (pmVar7->Token).str;
      psVar5[2].len = iVar1;
      iVar1 = (pmVar7->Listen).Host.len;
      psVar5[3].str = (pmVar7->Listen).Host.str;
      psVar5[3].len = iVar1;
      local_18 = (main_GoConfig *)&(pmVar7->Listen).Port;
      sVar6 = sVar6 + -1;
      psVar3 = psVar5 + 4;
    } while (sVar6 != 0);
    puVar2 = (pmVar7->Target).Host.str;
    psVar5[4].str = *(uint8 **)local_18;
    psVar5[4].len = (int)puVar2;
    iVar1 = (pmVar7->Target).Port;
    psVar5[5].str = (uint8 *)(pmVar7->Target).Host.len;
    psVar5[5].len = iVar1;
    puVar2 = (pmVar7->Cert).str;
    psVar5[6].str = (uint8 *)pmVar7->PoolPort;
    psVar5[6].len = (int)puVar2;
    (**local_10)();
    return;
  }
  runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,~r0_03);
  extraout_RAX_05[1] = 0x1a;
  *extraout_RAX_05 = &DAT_00763d37;
  sVar6 = 6;
  psVar3 = &path;
  do {
    pmVar7 = local_18;
    psVar5 = psVar3;
    iVar1 = (pmVar7->Role).len;
    psVar5->str = (pmVar7->Role).str;
    psVar5->len = iVar1;
    iVar1 = (pmVar7->Mode).len;
    psVar5[1].str = (pmVar7->Mode).str;
    psVar5[1].len = iVar1;
    iVar1 = (pmVar7->Token).len;
    psVar5[2].str = (pmVar7->Token).str;
    psVar5[2].len = iVar1;
    iVar1 = (pmVar7->Listen).Host.len;
    psVar5[3].str = (pmVar7->Listen).Host.str;
    psVar5[3].len = iVar1;
    local_18 = (main_GoConfig *)&(pmVar7->Listen).Port;
    sVar6 = sVar6 + -1;
    psVar3 = psVar5 + 4;
  } while (sVar6 != 0);
  puVar2 = (pmVar7->Target).Host.str;
  psVar5[4].str = *(uint8 **)local_18;
  psVar5[4].len = (int)puVar2;
  iVar1 = (pmVar7->Target).Port;
  psVar5[5].str = (uint8 *)(pmVar7->Target).Host.len;
  psVar5[5].len = iVar1;
  puVar2 = (pmVar7->Cert).str;
  psVar5[6].str = (uint8 *)pmVar7->PoolPort;
  psVar5[6].len = (int)puVar2;
  (**local_10)();
  return;
}

